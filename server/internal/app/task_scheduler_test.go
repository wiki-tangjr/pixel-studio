package app

import (
	"container/heap"
	"sync"
	"sync/atomic"
	"testing"
)

// 优先级队列顺序：高优先级先出，同优先级按 FIFO(seq)。
func TestJobPriorityQueueOrder(t *testing.T) {
	pq := jobPQ{}
	heap.Init(&pq)
	heap.Push(&pq, &scheduledJob{priority: 1, seq: 1})
	heap.Push(&pq, &scheduledJob{priority: 5, seq: 2})
	heap.Push(&pq, &scheduledJob{priority: 5, seq: 3})
	heap.Push(&pq, &scheduledJob{priority: 3, seq: 4})
	exp := [][2]int64{{5, 2}, {5, 3}, {3, 4}, {1, 1}}
	for _, e := range exp {
		j := heap.Pop(&pq).(*scheduledJob)
		if int64(j.priority) != e[0] || j.seq != e[1] {
			t.Fatalf("pop order wrong: got pri=%d seq=%d want pri=%d seq=%d", j.priority, j.seq, e[0], e[1])
		}
	}
}

// 按用户并发上限：用户已达上限的任务被跳过，转而调度低优先级但有名额的其他用户任务；被跳过的留在队列。
func TestPickEligibleRespectsPerUserLimit(t *testing.T) {
	s := &taskScheduler{running: map[int64]int{}, maxTotal: 8}
	s.cond = sync.NewCond(&s.mu)
	s.running[1] = 1 // 用户1已在跑1个，limit=1 → 满
	heap.Push(&s.pq, &scheduledJob{priority: 100, seq: 1, userID: 1, limit: 1})
	heap.Push(&s.pq, &scheduledJob{priority: 1, seq: 2, userID: 2, limit: 2})

	s.mu.Lock()
	chosen := s.pickEligibleLocked()
	s.mu.Unlock()
	if chosen == nil || chosen.userID != 2 {
		t.Fatalf("should skip user1 at limit and pick user2, got %+v", chosen)
	}
	if s.pq.Len() != 1 {
		t.Fatalf("skipped job must be returned to queue, len=%d", s.pq.Len())
	}
}

// 抗饥饿：aging 轮（每 schedulerAgingEvery 次）改选「等待最久」的任务，无视优先级，防低优先级用户饿死。
func TestSchedulerAgingPicksOldest(t *testing.T) {
	s := &taskScheduler{running: map[int64]int{}, maxTotal: 8}
	s.cond = sync.NewCond(&s.mu)
	s.pickCount = schedulerAgingEvery - 1 // 下一次为 aging 轮
	heap.Push(&s.pq, &scheduledJob{priority: 100, seq: 9, userID: 1, limit: 5}) // 高优先级、较新
	heap.Push(&s.pq, &scheduledJob{priority: 1, seq: 2, userID: 2, limit: 5})   // 低优先级、最老
	s.mu.Lock()
	chosen := s.pickEligibleLocked()
	s.mu.Unlock()
	if chosen == nil || chosen.seq != 2 {
		t.Fatalf("aging turn must pick oldest waiting job (seq=2) regardless of priority, got %+v", chosen)
	}
	// 非 aging 轮仍按优先级
	s.pickCount = 0
	heap.Push(&s.pq, &scheduledJob{priority: 100, seq: 9, userID: 1, limit: 5})
	s.mu.Lock()
	chosen2 := s.pickEligibleLocked()
	s.mu.Unlock()
	if chosen2 == nil || chosen2.priority != 100 {
		t.Fatalf("non-aging turn must pick highest priority, got %+v", chosen2)
	}
}

// 全局并发上限：达到 maxTotal 时不再调度。
func TestPickEligibleGlobalLimit(t *testing.T) {
	s := &taskScheduler{running: map[int64]int{}, maxTotal: 1}
	s.cond = sync.NewCond(&s.mu)
	s.total = 1
	heap.Push(&s.pq, &scheduledJob{priority: 5, seq: 1, userID: 1, limit: 5})
	s.mu.Lock()
	chosen := s.pickEligibleLocked()
	s.mu.Unlock()
	if chosen != nil {
		t.Fatal("global max reached → must dispatch nothing")
	}
}

// 端到端：所有入队任务最终都执行（有界并发不丢任务）。
func TestSchedulerRunsAllJobs(t *testing.T) {
	s := newTaskScheduler(2)
	const n = 12
	var wg sync.WaitGroup
	wg.Add(n)
	var count int64
	for i := 0; i < n; i++ {
		s.submit(1, int64(i%3+1), 2, func() {
			atomic.AddInt64(&count, 1)
			wg.Done()
		})
	}
	wg.Wait()
	if atomic.LoadInt64(&count) != int64(n) {
		t.Fatalf("expected all %d jobs to run, got %d", n, count)
	}
}
