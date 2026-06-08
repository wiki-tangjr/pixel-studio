package app

import (
	"container/heap"
	"sync"
)

// 任务调度器（M3）：把异步任务从「无界 goroutine 直跑」改为「带优先级 + 全局并发上限 + 按用户(会员档)并发上限」的有界队列。
// 单实例内存实现（与本项目单实例部署一致）：高档会员任务优先出队、可更高并发；低档排队靠后、并发受限。

type scheduledJob struct {
	priority int   // 越大越优先（来自会员档 QueuePriority）
	seq      int64 // 同优先级按入队顺序 FIFO
	userID   int64
	limit    int // 该用户同时执行上限（来自会员档 ConcurrencyLimit）
	run      func()
}

type jobPQ []*scheduledJob

func (pq jobPQ) Len() int { return len(pq) }
func (pq jobPQ) Less(i, j int) bool {
	if pq[i].priority != pq[j].priority {
		return pq[i].priority > pq[j].priority
	}
	return pq[i].seq < pq[j].seq
}
func (pq jobPQ) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }
func (pq *jobPQ) Push(x any)   { *pq = append(*pq, x.(*scheduledJob)) }
func (pq *jobPQ) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	*pq = old[:n-1]
	return item
}

// schedulerAgingEvery：每 N 次调度强制选「等待最久」的任务（无视优先级），把低优先级用户的饥饿上界限制在 N 次内。
const schedulerAgingEvery = 4

type taskScheduler struct {
	mu        sync.Mutex
	cond      *sync.Cond
	pq        jobPQ
	running   map[int64]int // 各用户当前在跑数
	total     int
	maxTotal  int
	seq       int64
	pickCount int64
}

func newTaskScheduler(maxTotal int) *taskScheduler {
	if maxTotal <= 0 {
		maxTotal = 8
	}
	s := &taskScheduler{running: make(map[int64]int), maxTotal: maxTotal}
	s.cond = sync.NewCond(&s.mu)
	go s.dispatch()
	return s
}

var globalTaskScheduler = newTaskScheduler(EnvInt("TASK_MAX_CONCURRENCY", 8))

// submit 入队一个任务。priority 来自会员档（越大越优先），limit 为该用户并发上限（<=0 视为 1）。
func (s *taskScheduler) submit(priority int, userID int64, limit int, run func()) {
	s.mu.Lock()
	s.seq++
	heap.Push(&s.pq, &scheduledJob{priority: priority, seq: s.seq, userID: userID, limit: limit, run: run})
	s.cond.Signal()
	s.mu.Unlock()
}

func (s *taskScheduler) dispatch() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		job := s.pickEligibleLocked()
		for job == nil {
			s.cond.Wait()
			job = s.pickEligibleLocked()
		}
		s.total++
		s.running[job.userID]++
		go func(j *scheduledJob) {
			defer func() {
				// 任务自身 panic 已由 ExecuteTaskAsync 内部 recover 兜住；此处只回收并发名额。
				s.mu.Lock()
				s.total--
				s.running[j.userID]--
				if s.running[j.userID] <= 0 {
					delete(s.running, j.userID)
				}
				s.cond.Signal()
				s.mu.Unlock()
			}()
			j.run()
		}(job)
	}
}

// pickEligibleLocked 取一个「全局未满、且该用户未达并发上限」的可执行任务；找不到返回 nil。
//   - 常规：选最高优先级的可执行任务；
//   - 每第 schedulerAgingEvery 次：改选「等待最久(seq 最小)」的可执行任务（无视优先级），防止低优先级用户被高优先级持续插队而饥饿。
// 未被选中的任务全部放回堆。
func (s *taskScheduler) pickEligibleLocked() *scheduledJob {
	if s.total >= s.maxTotal || s.pq.Len() == 0 {
		return nil
	}
	fifoTurn := s.pickCount%schedulerAgingEvery == schedulerAgingEvery-1

	// 弹出全部（按优先级序），在可执行者中按模式择一。
	popped := make([]*scheduledJob, 0, s.pq.Len())
	for s.pq.Len() > 0 {
		popped = append(popped, heap.Pop(&s.pq).(*scheduledJob))
	}
	chooseIdx := -1
	for i, j := range popped {
		limit := j.limit
		if limit <= 0 {
			limit = 1
		}
		if j.userID > 0 && s.running[j.userID] >= limit {
			continue // 该用户已达并发上限，不可执行
		}
		if !fifoTurn {
			chooseIdx = i // 最高优先级的可执行者（popped 已按优先级序）
			break
		}
		if chooseIdx < 0 || popped[i].seq < popped[chooseIdx].seq {
			chooseIdx = i // 等待最久的可执行者
		}
	}
	var chosen *scheduledJob
	for i, j := range popped {
		if i == chooseIdx {
			chosen = j
			continue
		}
		heap.Push(&s.pq, j)
	}
	if chosen != nil {
		s.pickCount++
	}
	return chosen
}

// queueDepth 返回当前排队数（仅供观测/测试）。
func (s *taskScheduler) queueDepth() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pq.Len()
}
