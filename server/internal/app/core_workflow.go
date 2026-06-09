package app

import (
	"fmt"
	"log"
	"strconv"
	"time"
)

func (s *BusinessStateStore) PrepareTaskForBilling(userID int64, task TaskRecord, billing BillingSettingsConfig, actor string, ip string) (TaskRecord, bool, error) {
	if userID <= 0 {
		userID = task.UserID
	}
	if userID <= 0 {
		userID = 2
	}
	if actor == "" {
		actor = fmt.Sprintf("user-%d", userID)
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	req := CreateTaskRequest{
		UserID:         userID,
		ConversationID: task.ConversationID,
		TaskType:       task.TaskType,
		Prompt:         task.Prompt,
		GenerateCount:  task.GenerateNum,
		Resolution:     task.Resolution,
		Billing:        billing,
	}
	cost := taskCostAmount(req)
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.UserID = userID
	task.Metadata["user_id"] = userID
	task.Metadata["billing_status"] = "pending"
	task.Metadata["workflow_status"] = "pending"
	task.Metadata["cost"] = cost

	ok := false
	now := time.Now()
	err := s.stateStore.Update(func(state *RuntimeState) {
		balance := walletBalance(state.Wallets, userID)
		if !moneyGTE(balance, cost) { // 分级整数比较,与提现门禁统一;避免 float epsilon 误判余额不足拒单
			task.Status = "failed"
			task.Metadata["billing_status"] = "failed"
			task.Metadata["failure_reason"] = "余额不足"
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     actor,
				Action:    fmt.Sprintf("任务 #%d 扣费失败：余额不足", task.ID),
				Module:    "积分账务",
				IP:        ip,
				CreatedAt: now,
			}}, state.OperationLogs...)
			return
		}
		state.Wallets = debitWallet(state.Wallets, userID, cost)
		state.WalletTransactions = append([]WalletTransactionRecord{{
			ID:        state.WalletTxnNextID,
			UserID:    userID,
			Type:      "consume",
			RefType:   "task",
			RefID:     strconv.FormatInt(task.ID, 10),
			Amount:    -roundMoney(cost), // 流水量化口径与余额(subMoney)一致,杜绝逐笔累加≠Balance 的对账漂移
			Balance:   walletBalance(state.Wallets, userID),
			Remark:    fmt.Sprintf("创建任务 #%d 扣除积分", task.ID),
			CreatedAt: now,
		}}, state.WalletTransactions...)
		state.WalletTxnNextID++
		state.OperationLogs = append([]OperationLogRecord{{
			ID:        nextOperationLogID(state.OperationLogs),
			Actor:     actor,
			Action:    fmt.Sprintf("任务 #%d 扣除 %.2f 积分", task.ID, cost),
			Module:    "积分账务",
			IP:        ip,
			CreatedAt: now,
		}}, state.OperationLogs...)
		ok = true
	})
	if err != nil {
		return task, false, err
	}
	if !ok {
		return task, false, fmt.Errorf("积分余额不足")
	}
	task.Status = "processing"
	task.Metadata["billing_status"] = "charged"
	task.Metadata["workflow_status"] = "processing"
	task.Metadata["charged_at"] = now
	return task, true, nil
}

func (s *BusinessStateStore) FinalizeTaskExecution(task TaskRecord, options TaskCompletionOptions) TaskRecord {
	if options.UserID <= 0 {
		options.UserID = task.UserID
	}
	if options.UserID <= 0 {
		options.UserID = metadataInt64(task.Metadata, "user_id")
	}
	if options.UserID <= 0 {
		options.UserID = 2
	}
	if options.Actor == "" {
		options.Actor = fmt.Sprintf("user-%d", options.UserID)
	}
	if options.IP == "" {
		options.IP = "127.0.0.1"
	}
	if !options.RecordModel && !options.RecordStorage && !options.RecordAudit && !options.Notify {
		options.RecordModel = true
		options.RecordStorage = true
		options.RecordAudit = true
		options.Notify = true
	}
	now := time.Now()
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.UserID = options.UserID
	task.Metadata["user_id"] = options.UserID

	if options.ForceFail {
		if options.FailureMessage == "" {
			options.FailureMessage = "沙箱模型返回失败"
		}
		task.Status = "failed"
		task.Metadata["workflow_status"] = "failed"
		task.Metadata["failure_reason"] = options.FailureMessage
		task.Metadata["finished_at"] = now
	} else if options.RealModel && hasRealBackendURL(options.ModelBackend.BaseURL) && canUseRealModel(task) {
		// 真实模型执行：成功用网关结果；失败标记失败由下游 RefundOnFail 退款
		executed, modelErr := CompleteTaskWithModel(task, options.ModelBackend, options.Watermark, options.Moderation, options.SensitiveWords)
		task = executed
		task.UserID = options.UserID
		if task.Metadata == nil {
			task.Metadata = map[string]interface{}{}
		}
		task.Metadata["user_id"] = options.UserID
		task.Metadata["model_mode"] = "production"
		if modelErr != nil {
			task.Status = "failed"
			task.Metadata["workflow_status"] = "failed"
			task.Metadata["failure_reason"] = modelErr.Error()
			task.Metadata["finished_at"] = now
			if options.FailureMessage == "" {
				options.FailureMessage = modelErr.Error()
			}
		} else {
			task.Metadata["workflow_status"] = "succeeded"
			task.Metadata["storage_mode"] = "remote"
			task.Metadata["storage_status"] = "saved"
		}
	} else {
		task = CompleteTaskForLocalPreview(task)
		task.UserID = options.UserID
		if task.Metadata == nil {
			task.Metadata = map[string]interface{}{}
		}
		task.Metadata["user_id"] = options.UserID
		task.Metadata["workflow_status"] = "succeeded"
		task.Metadata["model_mode"] = "sandbox"
		task.Metadata["storage_mode"] = "local-or-sandbox"
		task.Metadata["storage_status"] = "saved"
	}

	cost := metadataFloat64(task.Metadata, "cost")
	if cost <= 0 {
		cost = taskCostAmount(CreateTaskRequest{
			TaskType:      task.TaskType,
			GenerateCount: task.GenerateNum,
			Resolution:    task.Resolution,
		})
	}

	// 退款资格判定必须在进入 stateStore.Update 临界区之前完成：
	// RefundClaim 会调用 TaskStore（其内部又走 stateStore.Update），若放进闭包会造成嵌套加锁/死锁。
	// 注入 RefundClaim 时由它做原子单赢家抢占（防并发/重复退款，跨进程也安全）；
	// 未注入时退回到基于快照 billing_status=="charged" 的幂等判断（防止对从未扣费/已退款的任务再次退款）。
	refundProceed := false
	if task.Status == "failed" && options.RefundOnFail && cost > 0 {
		if options.RefundClaim != nil {
			refundProceed = options.RefundClaim()
		} else {
			billingStatus, _ := task.Metadata["billing_status"].(string)
			refundProceed = billingStatus == "charged"
		}
	}

	finalizeErr := s.stateStore.Update(func(state *RuntimeState) {
		if options.RecordModel {
			modelStatus := "succeeded"
			modelMessage := "模型沙箱调用完成，未调用真实生产模型。"
			if task.Status == "failed" {
				modelStatus = "failed"
				modelMessage = options.FailureMessage
			}
			state.ModelCalls = append([]ModelCallRecord{{
				ID:          state.ModelCallNextID,
				TaskID:      task.ID,
				UserID:      options.UserID,
				BackendID:   task.BackendID,
				BackendName: task.BackendName,
				Mode:        "sandbox",
				Status:      modelStatus,
				Message:     modelMessage,
				LatencyMS:   820,
				Metadata: map[string]interface{}{
					"task_type":  task.TaskType,
					"resolution": task.Resolution,
				},
				CreatedAt: now,
			}}, state.ModelCalls...)
			state.ModelCallNextID++
		}
		if options.RecordStorage && task.Status == "succeeded" {
			state.ExternalServiceTests = append([]ExternalServiceTestRecord{{
				ID:      state.ExternalServiceTestNextID,
				Service: "storage",
				Action:  "save_generated_asset",
				Status:  "ready",
				Mode:    "local-or-sandbox",
				Message: "生成作品已写入本地/沙箱存储引用。",
				Actor:   options.Actor,
				IP:      options.IP,
				Metadata: map[string]interface{}{
					"task_id": task.ID,
					"url":     firstTaskImageURL(task),
				},
				CreatedAt: now,
			}}, state.ExternalServiceTests...)
			state.ExternalServiceTestNextID++
		}
		if refundProceed {
			state.Wallets = creditWallet(state.Wallets, options.UserID, cost)
			state.WalletTransactions = append([]WalletTransactionRecord{{
				ID:        state.WalletTxnNextID,
				UserID:    options.UserID,
				Type:      "refund",
				RefType:   "task",
				RefID:     strconv.FormatInt(task.ID, 10),
				Amount:    roundMoney(cost), // 量化口径与余额一致

				Balance:   walletBalance(state.Wallets, options.UserID),
				Remark:    fmt.Sprintf("任务 #%d 失败退回积分", task.ID),
				CreatedAt: now,
			}}, state.WalletTransactions...)
			state.WalletTxnNextID++
			task.Metadata["billing_status"] = "refunded"
		}
		if options.Notify {
			message := "任务已完成，作品已保存。"
			status := "queued"
			if task.Status == "failed" {
				message = "任务失败，积分已按规则处理。"
				status = "warning"
			}
			state.Notifications = append([]NotificationRecord{{
				ID:      state.NotificationNextID,
				UserID:  options.UserID,
				Channel: "in_app",
				Scene:   "task",
				Status:  status,
				Message: message,
				Metadata: map[string]interface{}{
					"task_id": task.ID,
					"status":  task.Status,
				},
				CreatedAt: now,
			}}, state.Notifications...)
			state.NotificationNextID++
		}
		if options.RecordAudit {
			action := fmt.Sprintf("任务 #%d 完成并保存作品", task.ID)
			if task.Status == "failed" {
				action = fmt.Sprintf("任务 #%d 执行失败", task.ID)
			}
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     options.Actor,
				Action:    action,
				Module:    "生图任务",
				IP:        options.IP,
				CreatedAt: now,
			}}, state.OperationLogs...)
		}
		trimRuntimeCollections(state)
	})
	// 持久化错误不再静默丢弃：退款资格已在 RefundClaim 抢占并落库，若此处钱包入账落库失败，
	// 退款会被永久吞掉(billing_status=refunded 已落库，幂等判断不再放行)。记录告警供巡检/人工补偿。
	if finalizeErr != nil {
		if refundProceed {
			log.Printf("[finalize][告警] 任务 #%d 退款已抢占但钱包入账落库失败，需补偿退款 %.4f(用户 %d): %v",
				task.ID, cost, options.UserID, finalizeErr)
		} else {
			log.Printf("[finalize] 任务 #%d 收尾持久化失败: %v", task.ID, finalizeErr)
		}
	}
	return task
}

func (s *BusinessStateStore) RetryTask(task TaskRecord, actor string, ip string) TaskRecord {
	userID := task.UserID
	if userID <= 0 {
		userID = metadataInt64(task.Metadata, "user_id")
	}
	if userID <= 0 {
		userID = 2
	}
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.UserID = userID
	task.Status = "retrying"
	task.Metadata["retry_count"] = metadataInt64(task.Metadata, "retry_count") + 1
	task.Metadata["workflow_status"] = "retrying"
	task.Metadata["last_retry_at"] = time.Now()
	return s.FinalizeTaskExecution(task, TaskCompletionOptions{
		UserID:        userID,
		Actor:         actor,
		IP:            ip,
		RefundOnFail:  true,
		Notify:        true,
		RecordModel:   true,
		RecordStorage: true,
		RecordAudit:   true,
	})
}

func (s *BusinessStateStore) RunSandboxWorkflow(userID int64, providerID string, amount float64, taskReq CreateTaskRequest, config PublicSiteConfig, taskRepo TaskRepository, actor string, ip string) map[string]interface{} {
	if userID <= 0 {
		userID = 2
	}
	if actor == "" {
		actor = fmt.Sprintf("user-%d", userID)
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	if amount <= 0 {
		amount = config.OperationsSettings.Billing.MinRechargeAmount
	}
	if providerID == "" {
		if provider, ok := firstEnabledPaymentProvider(config, ""); ok {
			providerID = provider.ID
		} else {
			providerID = "yipay"
		}
	}

	order := s.CreateRechargeOrder(userID, CreateRechargeOrderRequest{ProviderID: providerID, Amount: amount}, config.OperationsSettings.Billing)
	provider, _ := firstEnabledPaymentProvider(config, providerID)
	paidOrder, _, _ := s.MarkRechargeOrderPaidWithCallback(order.OrderNo, providerID, buildInternalSandboxPaymentCallbackMetadata(order, provider))
	// 分销返佣：给付款人上级/上上级记佣金（幂等，按订单号去重）。
	s.CreditReferralCommission(paidOrder, config.OperationsSettings.Commission)
	// 订阅会员：若为订阅订单则开通/续期会员（幂等，非订阅订单自动跳过）。
	s.ActivateMembership(paidOrder, config.OperationsSettings.Membership)

	taskReq.UserID = userID
	taskReq.Billing = config.OperationsSettings.Billing
	if taskReq.TaskType == "" {
		taskReq.TaskType = "image_generate"
	}
	if taskReq.Prompt == "" {
		taskReq.Prompt = "沙箱闭环演练生成一张商业可用图片。"
	}
	_ = applyGenerationPolicy(&taskReq, config.OperationsSettings.Generation)
	if backend, err := PickBackend(config.ModelRouting, "image_generate"); err == nil {
		taskReq.BackendID = backend.ID
		taskReq.BackendName = backend.Name
		taskReq.BackendType = backend.BackendType
		taskReq.Endpoint = backend.BaseURL
	}
	task := taskRepo.CreateTask(taskReq)
	prepared, ok, billingErr := s.PrepareTaskForBilling(userID, task, config.OperationsSettings.Billing, actor, ip)
	if !ok {
		task = taskRepo.UpdateTask(prepared)
		return map[string]interface{}{
			"ok":      false,
			"order":   paidOrder,
			"task":    sanitizeTaskForUser(task),
			"message": billingErr.Error(),
		}
	}
	task = s.FinalizeTaskExecution(prepared, TaskCompletionOptions{
		UserID:        userID,
		Actor:         actor,
		IP:            ip,
		RefundOnFail:  true,
		Notify:        true,
		RecordModel:   true,
		RecordStorage: true,
		RecordAudit:   true,
	})
	task = taskRepo.UpdateTask(task)
	return map[string]interface{}{
		"ok":      true,
		"order":   paidOrder,
		"task":    sanitizeTaskForUser(task),
		"work":    BuildWorksFromTasks(userID, []TaskRecord{task}, map[string]bool{}),
		"message": "沙箱支付、积分入账、任务扣费、模型演练、作品保存已完成。",
	}
}

func (s *BusinessStateStore) BuildCoreWorkflowSummary(config PublicSiteConfig, state RuntimeState) CoreWorkflowSummary {
	orders := firstRechargeOrders(state.RechargeOrders, 12)
	tasks := firstTasks(state.Tasks, 12)
	transactions := state.WalletTransactions
	if len(transactions) > 16 {
		transactions = transactions[:16]
	}
	paymentEvents := state.PaymentCallbacks
	if len(paymentEvents) > 12 {
		paymentEvents = paymentEvents[:12]
	}
	modelCalls := state.ModelCalls
	if len(modelCalls) > 12 {
		modelCalls = modelCalls[:12]
	}
	notifications := state.Notifications
	if len(notifications) > 12 {
		notifications = notifications[:12]
	}
	storageTests := make([]ExternalServiceTestRecord, 0)
	for _, item := range state.ExternalServiceTests {
		if item.Service == "storage" {
			storageTests = append(storageTests, item)
		}
		if len(storageTests) >= 8 {
			break
		}
	}

	overview := map[string]interface{}{
		"orders":             len(state.RechargeOrders),
		"pending_orders":     countOrdersByStatus(state.RechargeOrders, "pending"),
		"paid_orders":        countOrdersByStatus(state.RechargeOrders, "paid"),
		"exception_orders":   countOrderExceptions(state.RechargeOrders),
		"tasks":              len(state.Tasks),
		"succeeded_tasks":    countTasksByStatus(state.Tasks, "succeeded"),
		"failed_tasks":       countTasksByStatus(state.Tasks, "failed"),
		"processing_tasks":   countProcessingTasks(state.Tasks),
		"wallet_txns":        len(state.WalletTransactions),
		"payment_callbacks":  len(state.PaymentCallbacks),
		"model_calls":        len(state.ModelCalls),
		"notifications":      len(state.Notifications),
		"works":              countWorksFromTasks(state.Tasks),
		"storage_save_tests": len(storageTests),
	}

	return CoreWorkflowSummary{
		Overview:      overview,
		Alerts:        buildCoreWorkflowAlerts(config, state),
		Orders:        orders,
		Tasks:         tasks,
		Wallets:       state.Wallets,
		Transactions:  transactions,
		PaymentEvents: paymentEvents,
		ModelCalls:    modelCalls,
		StorageTests:  storageTests,
		Notifications: notifications,
		OperationLogs: firstOperationLogs(state.OperationLogs, 16),
		SandboxFlags: map[string]interface{}{
			"payment_sandbox":           PaymentSandboxRuntimeEnabled(config),
			"model_production_enabled":  config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false),
			"storage_object_enabled":    config.OperationsSettings.Storage.ObjectStorageEnabled,
			"notification_smtp_enabled": config.OperationsSettings.Notification.SMTPEnabled,
			"notification_sms_enabled":  config.OperationsSettings.Notification.SMSEnabled,
		},
		GeneratedAt: time.Now(),
	}
}

// ExecuteTaskAsync 在后台执行任务（调真实模型或沙箱），避免慢模型撑爆 HTTP 超时。
// 任务应已置为 processing 并入库；本函数完成后把最终结果（成功/失败+退款）写回。
func ExecuteTaskAsync(store *BusinessStateStore, repo TaskRepository, task TaskRecord, opts TaskCompletionOptions) {
	// 深拷贝元数据 map：task 以值传入，但 Metadata 是引用类型，与调用方（如 HTTP 202 响应序列化）共享同一 map。
	// 后台 goroutine 会改写 Metadata，若不复制会与调用方读写同一 map 造成数据竞争。
	task.Metadata = cloneTaskMetadata(task.Metadata)
	// 注入原子退款抢占：确保「巡检」与「在飞 goroutine」并发时退款只发生一次（单赢家）。
	if opts.RefundClaim == nil && repo != nil {
		taskID := task.ID
		opts.RefundClaim = func() bool { return repo.ClaimTaskRefund(taskID) }
	}
	// M3：经调度器入队（带优先级 + 全局/按用户并发上限），替代无界 goroutine 直跑。
	globalTaskScheduler.submit(opts.QueuePriority, opts.UserID, opts.ConcurrencyLimit, func() {
		defer func() {
			if r := recover(); r != nil {
				// 用最新记录而非陈旧快照收尾，避免覆盖执行期间已落库的状态；退款由 RefundClaim 原子抢占，幂等。
				latest, err := repo.FindTask(task.ID)
				if err != nil {
					latest = task
				}
				// 若任务已到终态（成功/失败），说明 panic 发生在收尾之后：不再强制失败/退款，
				// 避免对已出图的成功任务退款（出图 + 退款）或覆盖已写入的终态。
				if latest.Status == "succeeded" || latest.Status == "failed" {
					return
				}
				recovered := store.FinalizeTaskExecution(latest, TaskCompletionOptions{
					UserID:         opts.UserID,
					Actor:          opts.Actor,
					IP:             opts.IP,
					ForceFail:      true,
					FailureMessage: fmt.Sprintf("执行异常: %v", r),
					RefundOnFail:   opts.RefundOnFail,
					Notify:         opts.Notify,
					RecordModel:    opts.RecordModel,
					RecordAudit:    opts.RecordAudit,
					RefundClaim:    opts.RefundClaim,
				})
				repo.UpdateTaskIfStatus(recovered, "processing", "retrying")
			}
		}()
		finalized := store.FinalizeTaskExecution(task, opts)
		// 仅当任务仍归本 goroutine 所有（processing/retrying）时才写回；
		// 若已被巡检抢占判失败并退款，丢弃本次结果，避免把记录覆盖回成功造成「退款 + 出图」（免费出图）。
		repo.UpdateTaskIfStatus(finalized, "processing", "retrying")
	})
}

func taskCostAmount(req CreateTaskRequest) float64 {
	cost := EstimateTaskCost(req)
	return mapFloat64(cost, "amount")
}

func mapFloat64(values map[string]interface{}, key string) float64 {
	switch value := values[key].(type) {
	case float64:
		return value
	case float32:
		return float64(value)
	case int:
		return float64(value)
	case int64:
		return float64(value)
	case string:
		number, _ := strconv.ParseFloat(value, 64)
		return number
	default:
		return 0
	}
}

func metadataFloat64(metadata map[string]interface{}, key string) float64 {
	if metadata == nil {
		return 0
	}
	return mapFloat64(metadata, key)
}

func metadataInt64(metadata map[string]interface{}, key string) int64 {
	if metadata == nil {
		return 0
	}
	switch value := metadata[key].(type) {
	case int64:
		return value
	case int:
		return int64(value)
	case float64:
		return int64(value)
	case float32:
		return int64(value)
	default:
		return 0
	}
}

func countOrdersByStatus(items []RechargeOrderRecord, status string) int {
	count := 0
	for _, item := range items {
		if item.Status == status {
			count++
		}
	}
	return count
}

func countOrderExceptions(items []RechargeOrderRecord) int {
	count := 0
	for _, item := range items {
		if item.Status == "failed" || item.Status == "exception" {
			count++
		}
	}
	return count
}

func countTasksByStatus(items []TaskRecord, status string) int {
	count := 0
	for _, item := range items {
		if item.Status == status {
			count++
		}
	}
	return count
}

func countProcessingTasks(items []TaskRecord) int {
	count := 0
	for _, item := range items {
		if item.Status == "pending" || item.Status == "queued" || item.Status == "processing" || item.Status == "retrying" {
			count++
		}
	}
	return count
}

func countWorksFromTasks(items []TaskRecord) int {
	count := 0
	for _, item := range items {
		if item.Status == "succeeded" && firstTaskImageURL(item) != "" {
			count++
		}
	}
	return count
}

func buildCoreWorkflowAlerts(config PublicSiteConfig, state RuntimeState) []map[string]interface{} {
	alerts := make([]map[string]interface{}, 0)
	if !PaymentSandboxRuntimeEnabled(config) {
		alerts = append(alerts, map[string]interface{}{"level": "danger", "title": "支付沙箱关闭", "message": "订单到积分入账闭环无法演练。"})
	}
	if countOrderExceptions(state.RechargeOrders) > 0 {
		alerts = append(alerts, map[string]interface{}{"level": "warn", "title": "存在异常订单", "message": "请在后台订单里修正状态。"})
	}
	if countTasksByStatus(state.Tasks, "failed") > 0 {
		alerts = append(alerts, map[string]interface{}{"level": "warn", "title": "存在失败任务", "message": "可在业务闭环页手动重试。"})
	}
	if len(state.ModelCalls) == 0 {
		alerts = append(alerts, map[string]interface{}{"level": "info", "title": "模型调用未演练", "message": "创建一次沙箱生图任务即可生成记录。"})
	}
	if len(alerts) == 0 {
		alerts = append(alerts, map[string]interface{}{"level": "ok", "title": "核心链路正常", "message": "支付、积分、任务、作品和审计已有记录。"})
	}
	return alerts
}

func firstOperationLogs(items []OperationLogRecord, limit int) []OperationLogRecord {
	if limit <= 0 || len(items) <= limit {
		return items
	}
	return items[:limit]
}

func trimRuntimeCollections(state *RuntimeState) {
	// 资金审计链（WalletTransactions / PaymentCallbacks / AffiliateRecords）不参与裁剪：
	// 保留全量，避免每次任务完成时静默截断资金流水/支付回调/分销返佣记录。
	// 其余非资金集合（模型调用/通知/服务测试/操作日志）维持原有上限裁剪。
	if len(state.ModelCalls) > 160 {
		state.ModelCalls = state.ModelCalls[:160]
	}
	if len(state.Notifications) > 160 {
		state.Notifications = state.Notifications[:160]
	}
	if len(state.ExternalServiceTests) > 160 {
		state.ExternalServiceTests = state.ExternalServiceTests[:160]
	}
	if len(state.OperationLogs) > 500 {
		state.OperationLogs = state.OperationLogs[:500]
	}
}
