package app

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

type UATSummary struct {
	Ready    int `json:"ready"`
	Warning  int `json:"warning"`
	Critical int `json:"critical"`
	Info     int `json:"info"`
	Total    int `json:"total"`
}

type UATCheckItem struct {
	Key       string     `json:"key"`
	Module    string     `json:"module"`
	Title     string     `json:"title"`
	Status    string     `json:"status"`
	Message   string     `json:"message"`
	Action    string     `json:"action"`
	Link      string     `json:"link,omitempty"`
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

type UATConsistencyCheck struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Count   int    `json:"count"`
}

type UATDeliveryChecklistSummary struct {
	Ready    int `json:"ready"`
	Warning  int `json:"warning"`
	Critical int `json:"critical"`
	Info     int `json:"info"`
	Total    int `json:"total"`
}

type UATDeliveryChecklistItem struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Message  string `json:"message"`
	Action   string `json:"action"`
	Link     string `json:"link,omitempty"`
	Required bool   `json:"required"`
	Evidence string `json:"evidence,omitempty"`
}

type UATHandoffStep struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	Owner   string `json:"owner"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Action  string `json:"action"`
	Link    string `json:"link,omitempty"`
}

type UATHandoffGuide struct {
	Ready      bool             `json:"ready"`
	Status     string           `json:"status"`
	Title      string           `json:"title"`
	Message    string           `json:"message"`
	NextAction string           `json:"next_action"`
	Steps      []UATHandoffStep `json:"steps"`
}

type UATOperatorRunbookSection struct {
	Key      string   `json:"key"`
	Title    string   `json:"title"`
	Goal     string   `json:"goal"`
	Commands []string `json:"commands"`
	Checks   []string `json:"checks"`
	Notes    []string `json:"notes"`
}

type UATOperatorRunbook struct {
	Version     string                      `json:"version"`
	Title       string                      `json:"title"`
	Message     string                      `json:"message"`
	Sections    []UATOperatorRunbookSection `json:"sections"`
	Safeguards  []string                    `json:"safeguards"`
	GeneratedAt time.Time                   `json:"generated_at"`
}

type UATEvidenceMatrixItem struct {
	Key           string   `json:"key"`
	Title         string   `json:"title"`
	Status        string   `json:"status"`
	WhatItProves  string   `json:"what_it_proves"`
	Page          string   `json:"page,omitempty"`
	API           string   `json:"api,omitempty"`
	EvidenceFiles []string `json:"evidence_files"`
	Commands      []string `json:"commands"`
	Checks        []string `json:"checks"`
	NextAction    string   `json:"next_action"`
}

type UATRunRecord struct {
	RunID     string    `json:"run_id"`
	OrderNo   string    `json:"order_no,omitempty"`
	TaskID    int64     `json:"task_id,omitempty"`
	Status    string    `json:"status"`
	WorkURL   string    `json:"work_url,omitempty"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

type UATPanelResponse struct {
	Environment              string                        `json:"environment"`
	StorageDriver            string                        `json:"storage_driver"`
	StateStoreDriver         string                        `json:"state_store_driver"`
	ConfigVersion            int                           `json:"config_version"`
	ConfigHasDraft           bool                          `json:"config_has_draft"`
	Summary                  UATSummary                    `json:"summary"`
	DeliverySummary          UATDeliveryChecklistSummary   `json:"delivery_summary"`
	DeliveryChecklist        []UATDeliveryChecklistItem    `json:"delivery_checklist"`
	OperatorHandoff          UATHandoffGuide               `json:"operator_handoff"`
	OperatorRunbook          UATOperatorRunbook            `json:"operator_runbook"`
	SandboxCredentialMatrix  []SandboxCredentialMatrixItem `json:"sandbox_credential_matrix"`
	SandboxCredentialHandoff SandboxCredentialHandoff      `json:"sandbox_credential_handoff"`
	EvidenceMatrix           []UATEvidenceMatrixItem       `json:"evidence_matrix"`
	ArtifactVerification     ArtifactVerificationResponse  `json:"artifact_verification"`
	Items                    []UATCheckItem                `json:"items"`
	Consistency              []UATConsistencyCheck         `json:"consistency"`
	RecentRuns               []UATRunRecord                `json:"recent_runs"`
	ReportPreview            string                        `json:"report_preview"`
	GeneratedAt              time.Time                     `json:"generated_at"`
}

type UATCleanupResult struct {
	RemovedOrders           int     `json:"removed_orders"`
	RemovedTasks            int     `json:"removed_tasks"`
	RemovedTransactions     int     `json:"removed_transactions"`
	RemovedPaymentCallbacks int     `json:"removed_payment_callbacks"`
	RemovedModelCalls       int     `json:"removed_model_calls"`
	RemovedNotifications    int     `json:"removed_notifications"`
	RemovedStorageTests     int     `json:"removed_storage_tests"`
	ArchiveUpdated          bool    `json:"archive_updated"`
	ArchiveWarning          string  `json:"archive_warning,omitempty"`
	RestoredCredits         float64 `json:"restored_credits"`
	Message                 string  `json:"message"`
}

type UATReportResponse struct {
	FileName    string            `json:"file_name"`
	Content     string            `json:"content"`
	Snapshot    *UATPanelResponse `json:"snapshot,omitempty"`
	GeneratedAt time.Time         `json:"generated_at"`
}

type UATRepairResult struct {
	FixedOrders int      `json:"fixed_orders"`
	OrderNos    []string `json:"order_nos"`
	Message     string   `json:"message"`
}

type UATAcceptanceFinding struct {
	Source  string `json:"source"`
	Module  string `json:"module"`
	Title   string `json:"title"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Action  string `json:"action"`
	Link    string `json:"link,omitempty"`
	Count   int    `json:"count,omitempty"`
}

type UATAcceptanceReport struct {
	FileName             string                       `json:"file_name"`
	Ready                bool                         `json:"ready"`
	Verdict              string                       `json:"verdict"`
	Environment          string                       `json:"environment"`
	StorageDriver        string                       `json:"storage_driver"`
	StateStoreDriver     string                       `json:"state_store_driver"`
	GeneratedAt          time.Time                    `json:"generated_at"`
	Launch               LaunchReadinessResponse      `json:"launch"`
	UAT                  UATPanelResponse             `json:"uat"`
	Persistence          PersistenceHealthResponse    `json:"persistence"`
	ExternalServices     ExternalServicesSnapshot     `json:"external_services"`
	ArtifactVerification ArtifactVerificationResponse `json:"artifact_verification"`
	Blocking             []UATAcceptanceFinding       `json:"blocking"`
	Warnings             []UATAcceptanceFinding       `json:"warnings"`
	NextActions          []string                     `json:"next_actions"`
}

type ExternalServicesSnapshotSummary struct {
	Ready             int `json:"ready"`
	Warning           int `json:"warning"`
	Blocked           int `json:"blocked"`
	Untested          int `json:"untested"`
	Configured        int `json:"configured"`
	Sandbox           int `json:"sandbox"`
	ProductionBlocked int `json:"production_blocked"`
	MissingRequired   int `json:"missing_required"`
	RecentTests       int `json:"recent_tests"`
	SandboxOrders     int `json:"sandbox_orders"`
	Total             int `json:"total"`
}

type ExternalServicesSnapshot struct {
	Summary                  ExternalServicesSnapshotSummary `json:"summary"`
	Services                 []ExternalServiceStatus         `json:"services"`
	SandboxCredentialMatrix  []SandboxCredentialMatrixItem   `json:"sandbox_credential_matrix"`
	SandboxCredentialHandoff SandboxCredentialHandoff        `json:"sandbox_credential_handoff"`
	RecentTests              []ExternalServiceTestRecord     `json:"recent_tests"`
	SandboxOrders            []RechargeOrderRecord           `json:"sandbox_orders"`
	GeneratedAt              time.Time                       `json:"generated_at"`
}

type UATAcceptanceBundleManifest struct {
	ArtifactID             string    `json:"artifact_id"`
	Version                string    `json:"version"`
	AppName                string    `json:"app_name"`
	Environment            string    `json:"environment"`
	StorageDriver          string    `json:"storage_driver"`
	StateStoreDriver       string    `json:"state_store_driver"`
	ConfigVersion          int       `json:"config_version"`
	Ready                  bool      `json:"ready"`
	Verdict                string    `json:"verdict"`
	ArtifactCount          int       `json:"artifact_count"`
	BundleSizeBytes        int       `json:"bundle_size_bytes"`
	GeneratedAt            time.Time `json:"generated_at"`
	Safeguards             []string  `json:"safeguards"`
	RequiredOperatorChecks []string  `json:"required_operator_checks"`
}

type UATAcceptanceBundleFile struct {
	FileName    string      `json:"file_name"`
	Kind        string      `json:"kind"`
	ContentType string      `json:"content_type"`
	Description string      `json:"description"`
	SizeBytes   int         `json:"size_bytes"`
	Content     interface{} `json:"content"`
}

type UATAcceptanceBundle struct {
	FileName    string                      `json:"file_name"`
	Ready       bool                        `json:"ready"`
	Verdict     string                      `json:"verdict"`
	Manifest    UATAcceptanceBundleManifest `json:"manifest"`
	Files       []UATAcceptanceBundleFile   `json:"files"`
	NextActions []string                    `json:"next_actions"`
	GeneratedAt time.Time                   `json:"generated_at"`
}

func BuildUATPanel(config PublicSiteConfig, lifecycle ConfigLifecycleStatus, state RuntimeState, tasks []TaskRecord, stateStoreDriver string, persistedRunGroups ...[]UATRunRecord) UATPanelResponse {
	state.Tasks = tasks
	items := buildUATItems(config, lifecycle, state, tasks, stateStoreDriver)
	consistency := BuildUATConsistencyChecks(state, tasks)
	summary := summarizeUATItems(items, consistency)
	recentRuns := BuildRecentUATRuns(state, tasks, 6)
	if len(persistedRunGroups) > 0 {
		recentRuns = MergeUATRuns(recentRuns, persistedRunGroups[0], 6)
	}
	deliveryChecklist := BuildUATDeliveryChecklist(config, lifecycle, state, tasks, stateStoreDriver, recentRuns, consistency)
	artifactVerification := BuildArtifactVerification(nil)
	deliveryChecklist = append(deliveryChecklist, BuildArtifactVerificationDeliveryItem(artifactVerification))
	deliverySummary := summarizeUATDeliveryChecklist(deliveryChecklist)
	launch := BuildLaunchReadinessResponse(config, lifecycle, state.ExternalServiceTests)
	external := BuildExternalServicesSnapshot(config, state.ExternalServiceTests, firstRechargeOrders(state.RechargeOrders, 10))
	credentialMatrix := BuildSandboxCredentialMatrix(config)
	panel := UATPanelResponse{
		Environment:              AppEnv(),
		StorageDriver:            CurrentStorageDriver(),
		StateStoreDriver:         stateStoreDriver,
		ConfigVersion:            lifecycle.Version,
		ConfigHasDraft:           lifecycle.HasDraft,
		Summary:                  summary,
		DeliverySummary:          deliverySummary,
		DeliveryChecklist:        deliveryChecklist,
		OperatorHandoff:          BuildUATHandoffGuide(deliveryChecklist, deliverySummary, launch, external),
		OperatorRunbook:          BuildUATOperatorRunbook(),
		SandboxCredentialMatrix:  credentialMatrix,
		SandboxCredentialHandoff: BuildSandboxCredentialHandoff(credentialMatrix),
		EvidenceMatrix:           BuildUATEvidenceMatrix(deliveryChecklist, artifactVerification),
		ArtifactVerification:     artifactVerification,
		Items:                    items,
		Consistency:              consistency,
		RecentRuns:               recentRuns,
		GeneratedAt:              time.Now(),
	}
	panel.ReportPreview = BuildUATReportText(panel)
	return panel
}

func buildUATItems(config PublicSiteConfig, lifecycle ConfigLifecycleStatus, state RuntimeState, tasks []TaskRecord, stateStoreDriver string) []UATCheckItem {
	items := make([]UATCheckItem, 0, 14)
	add := func(key, module, title, status, message, action, link string, updatedAt *time.Time) {
		items = append(items, UATCheckItem{Key: key, Module: module, Title: title, Status: status, Message: message, Action: action, Link: link, UpdatedAt: updatedAt})
	}

	if strings.EqualFold(CurrentStorageDriver(), "postgres") && stateStoreDriver == "postgres-jsonb" {
		add("postgres_storage", "数据", "Postgres 持久化", "ready", "预生产数据默认写入 Postgres。", "按迁移脚本初始化即可。", "/admin/launch-readiness", nil)
	} else if IsReleaseEnv() {
		add("postgres_storage", "数据", "Postgres 持久化", "critical", "当前不是 Postgres 持久化。", "预生产必须设置 APP_STORAGE_DRIVER=postgres。", "/admin/launch-readiness", nil)
	} else {
		add("postgres_storage", "数据", "Postgres 持久化", "warning", "本地仍使用 JSON 开发存储。", "预生产切到 Postgres。", "/admin/launch-readiness", nil)
	}

	if lifecycle.Version > 0 && !lifecycle.HasDraft {
		add("config_published", "配置", "配置已发布", "ready", "当前没有未发布草稿。", "继续 UAT。", "/admin/config-center", &lifecycle.PublishedAt)
	} else if lifecycle.HasDraft {
		add("config_published", "配置", "配置已发布", "warning", "存在未发布草稿。", "发布后再验收。", "/admin/config-center", &lifecycle.LastDraftAt)
	} else {
		add("config_published", "配置", "配置已发布", "warning", "配置仍是默认版本。", "确认后发布一次。", "/admin/config-center", nil)
	}

	if PaymentSandboxRuntimeEnabled(config) {
		add("payment_sandbox", "支付", "支付沙箱", "ready", "沙箱支付可用，生产扣款受保护。", "可创建测试订单。", "/admin/external-services", nil)
	} else {
		add("payment_sandbox", "支付", "支付沙箱", "critical", "沙箱支付未开启。", "开启沙箱后再做充值验收。", "/admin/config-center", nil)
	}

	if _, ok := firstEnabledPaymentProvider(config, ""); ok {
		add("payment_provider", "支付", "支付渠道", "ready", "已有启用渠道。", "可测试连接。", "/admin/external-services", nil)
	} else {
		add("payment_provider", "支付", "支付渠道", "critical", "没有启用支付渠道。", "启用至少一个沙箱渠道。", "/admin/config-center", nil)
	}

	if backend, err := PickBackend(config.ModelRouting, "image_generate"); err == nil && backend.Enabled {
		status := "ready"
		message := "模型路由可选中沙箱节点。"
		if config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false) {
			status = "warning"
			message = "模型生产调用开关已开启，请确认只连沙箱。"
		}
		add("model_route", "模型", "模型沙箱路由", status, message, "测试路由探测。", "/admin/external-services", nil)
	} else {
		add("model_route", "模型", "模型沙箱路由", "critical", "没有可用生图模型节点。", "配置一个沙箱模型节点。", "/admin/model-routing", nil)
	}

	storageStatus := "warning"
	storageMessage := "当前可用本地存储，外部对象存储待测试。"
	if latestStorageTestReadyForConfig(state.ExternalServiceTests, config.OperationsSettings.Storage) {
		storageStatus = "ready"
		storageMessage = "对象存储或本地写入已通过测试。"
	}
	add("storage_sandbox", "存储", "对象存储沙箱", storageStatus, storageMessage, "执行存储检查。", "/admin/external-services", latestTestTime(state.ExternalServiceTests, "storage"))

	notificationStatus := "info"
	notificationMessage := "站内通知可用，短信保持沙箱/占位。"
	if config.OperationsSettings.Notification.SMTPEnabled {
		notificationStatus = "warning"
		notificationMessage = "SMTP 已开启，请先用沙箱邮箱测试。"
	}
	if latestExternalServiceTestReady(state.ExternalServiceTests, "smtp", "sms") {
		notificationStatus = "ready"
		notificationMessage = "通知沙箱测试已有记录。"
	}
	add("notification_sandbox", "通知", "通知沙箱", notificationStatus, notificationMessage, "测试 SMTP/短信。", "/admin/external-services", latestTestTime(state.ExternalServiceTests, "smtp"))

	if latestExternalServiceTestReady(state.ExternalServiceTests, "payment", "model", "storage") {
		add("external_tests", "联调", "外部服务测试", "ready", "支付、模型或存储已有通过记录。", "继续核心链路验收。", "/admin/external-services", nil)
	} else {
		add("external_tests", "联调", "外部服务测试", "warning", "部分外部服务还未测试。", "逐项点击测试。", "/admin/external-services", nil)
	}

	if countOrdersByStatus(state.RechargeOrders, "paid") > 0 && hasWalletTransaction(state.WalletTransactions, "order") {
		add("order_wallet", "账务", "订单到积分", "ready", "已有支付入账和积分流水。", "可导出验收报告。", "/admin/core-workflow", nil)
	} else {
		add("order_wallet", "账务", "订单到积分", "warning", "还没有完整充值入账记录。", "执行一键 UAT 演练。", "/admin/uat", nil)
	}

	if countTasksByStatus(tasks, "succeeded") > 0 && countWorksFromTasks(tasks) > 0 {
		add("task_work", "生图", "任务到作品", "ready", "成功任务已保存为作品。", "检查作品页。", "/works", nil)
	} else {
		add("task_work", "生图", "任务到作品", "warning", "还没有作品闭环记录。", "执行一键 UAT 演练。", "/admin/uat", nil)
	}

	if len(state.OperationLogs) > 0 {
		add("audit_log", "审计", "关键审计", "ready", "后台操作已有审计日志。", "保留记录。", "/admin/logs", nil)
	} else {
		add("audit_log", "审计", "关键审计", "warning", "审计日志为空。", "执行配置或联调操作。", "/admin/logs", nil)
	}

	guardStatus := "ready"
	guardMessage := "真实支付、生产模型和商业短信默认受保护。"
	if IsProductionEnv() || config.OperationsSettings.ExternalServices.PaymentServiceEnabled || config.OperationsSettings.ExternalServices.ModelServiceEnabled || config.OperationsSettings.Notification.SMSEnabled {
		guardStatus = "warning"
		guardMessage = "存在生产服务开关，请确认环境保护。"
	}
	add("production_guard", "安全", "生产开关保护", guardStatus, guardMessage, "仅沙箱联调。", "/admin/launch-readiness", nil)

	return items
}

func BuildUATDeliveryChecklist(config PublicSiteConfig, lifecycle ConfigLifecycleStatus, state RuntimeState, tasks []TaskRecord, stateStoreDriver string, recentRuns []UATRunRecord, consistency []UATConsistencyCheck) []UATDeliveryChecklistItem {
	items := make([]UATDeliveryChecklistItem, 0, 12)
	add := func(key, title, status, message, action, link string, required bool, evidence string) {
		items = append(items, UATDeliveryChecklistItem{Key: key, Title: title, Status: status, Message: message, Action: action, Link: link, Required: required, Evidence: evidence})
	}

	if strings.EqualFold(CurrentStorageDriver(), "postgres") && stateStoreDriver == "postgres-jsonb" {
		add("postgres", "Postgres 持久化", "ready", "业务状态和 UAT 归档已走 Postgres。", "继续交付。", "/admin/launch-readiness", true, stateStoreDriver)
	} else if IsReleaseEnv() {
		add("postgres", "Postgres 持久化", "critical", "预生产不能使用本地 JSON。", "设置 APP_STORAGE_DRIVER=postgres。", "/admin/launch-readiness", true, CurrentStorageDriver())
	} else {
		add("postgres", "Postgres 持久化", "warning", "本地仍是开发存储。", "服务器 UAT 前切到 Postgres。", "/admin/launch-readiness", true, CurrentStorageDriver())
	}

	if lifecycle.Version > 0 && !lifecycle.HasDraft {
		add("config_published", "配置已发布", "ready", "当前没有未发布草稿。", "继续验收。", "/admin/config-center", true, fmt.Sprintf("v%d", lifecycle.Version))
	} else if lifecycle.HasDraft {
		add("config_published", "配置已发布", "warning", "还有草稿未发布。", "发布配置后再交付 UAT。", "/admin/config-center", true, "draft")
	} else {
		add("config_published", "配置已发布", "warning", "仍是默认配置版本。", "确认并发布一次配置。", "/admin/config-center", true, "default")
	}

	external := BuildExternalServicesSnapshot(config, state.ExternalServiceTests, firstRechargeOrders(state.RechargeOrders, 10))
	if external.Summary.MissingRequired > 0 {
		add("external_requirements", "外部服务清单", "warning", fmt.Sprintf("还有 %d 个必填沙箱字段待补。", external.Summary.MissingRequired), "到外部联调页按清单补齐。", "/admin/external-services", true, fmt.Sprintf("%d missing", external.Summary.MissingRequired))
	} else if external.Summary.Ready > 0 && external.Summary.Untested == 0 {
		add("external_requirements", "外部服务清单", "ready", "沙箱字段和最近联调记录已齐。", "继续验收。", "/admin/external-services", true, fmt.Sprintf("%d services", external.Summary.Total))
	} else {
		add("external_requirements", "外部服务清单", "warning", "部分服务还没完成联调。", "逐项点击测试连接。", "/admin/external-services", true, fmt.Sprintf("%d untested", external.Summary.Untested))
	}

	if PaymentSandboxRuntimeEnabled(config) && !config.OperationsSettings.ExternalServices.PaymentServiceEnabled {
		add("payment_guard", "支付生产保护", "ready", "仅允许沙箱订单和模拟回调。", "保持当前保护。", "/admin/external-services", true, "sandbox")
	} else {
		add("payment_guard", "支付生产保护", "critical", "真实扣款路径未处于安全保护。", "关闭生产支付并开启沙箱。", "/admin/config-center", true, "unsafe")
	}

	modelProductionOn := config.OperationsSettings.ExternalServices.ModelServiceEnabled || EnvBool("MODEL_SERVICE_ENABLED", false)
	if !modelProductionOn {
		add("model_guard", "模型生产保护", "ready", "默认不调用真实生产模型。", "真实沙箱 key 到位后再确认。", "/admin/external-services", true, "no-production-call")
	} else {
		add("model_guard", "模型生产保护", "warning", "模型生产开关已开启。", "确认只连接沙箱节点。", "/admin/config-center", true, "production-switch-on")
	}

	criticalConsistency := countUATConsistencyByStatus(consistency, "critical")
	if criticalConsistency == 0 {
		add("consistency", "核心链路一致性", "ready", "订单、积分、任务和作品没有阻断异常。", "继续导出验收包。", "/admin/uat", true, fmt.Sprintf("%d critical", criticalConsistency))
	} else {
		add("consistency", "核心链路一致性", "critical", fmt.Sprintf("还有 %d 个阻断异常。", criticalConsistency), "先修复一致性问题。", "/admin/uat", true, fmt.Sprintf("%d critical", criticalConsistency))
	}

	if len(recentRuns) > 0 {
		add("uat_run", "一键演练", "ready", "已有 UAT 演练记录。", "导出报告并归档。", "/admin/uat", true, recentRuns[0].RunID)
	} else {
		add("uat_run", "一键演练", "warning", "还没有 UAT 演练记录。", "点击一键演练。", "/admin/uat", true, "none")
	}

	if backups, err := ListLocalBackups(); err == nil && len(backups) > 0 {
		add("backup", "备份快照", "ready", "已有可归档备份快照。", "交付前再做一次 backup-all。", "/admin/backups", true, fmt.Sprintf("%d backups", len(backups)))
	} else if ensureWritableDir(localBackupDirPath()) {
		add("backup", "备份快照", "warning", "备份目录可写，但还没有快照。", "创建备份后交付 UAT。", "/admin/backups", true, "writable")
	} else {
		add("backup", "备份快照", "critical", "备份目录不可写。", "修复目录权限。", "/admin/backups", true, localBackupDirPath())
	}

	if fileExists("deploy/preprod.sh") && fileExists("deploy/docker-compose.preprod.yml") && fileExists("server/migrations/003_uat_preprod.sql") {
		add("deploy_assets", "部署资产", "ready", "预生产脚本、Compose 和迁移文件齐全。", "服务器执行 doctor 和 migrate-check。", "/admin/launch-readiness", true, "preprod assets")
	} else {
		add("deploy_assets", "部署资产", "critical", "预生产脚本或迁移文件缺失。", "补齐部署资产。", "/admin/launch-readiness", true, "missing")
	}

	if len(config.OperationsSettings.Security.CORSAllowedOrigins) > 0 && !containsString(config.OperationsSettings.Security.CORSAllowedOrigins, "*") && strongRuntimeSecret("JWT_SECRET") {
		add("security", "安全边界", "ready", "CORS 和 JWT 基础检查通过。", "普通用户 403 验收保留。", "/admin/launch-readiness", true, "cors+jwt")
	} else if IsReleaseEnv() {
		add("security", "安全边界", "critical", "CORS 或 JWT_SECRET 不满足预生产要求。", "补齐强密钥和明确域名。", "/admin/config-center", true, "runtime")
	} else {
		add("security", "安全边界", "warning", "本地可用，服务器 UAT 前需换强密钥和域名。", "执行 preprod doctor。", "/admin/launch-readiness", true, "local")
	}

	add("acceptance_bundle", "验收包归档", "info", "导出 JSON 验收包后交付给测试人员。", "点击导出验收包。", "/admin/uat", false, "manual")

	return items
}

func BuildArtifactVerificationDeliveryItem(report ArtifactVerificationResponse) UATDeliveryChecklistItem {
	status := "ready"
	message := "验收包、预生产体检、迁移报告、恢复演练、备份 manifest、smoke 和 CI 报告可用于 UAT 留档。"
	action := "继续交付。"
	evidence := fmt.Sprintf("%d manifest / %d 验收包 / %d 体检 / %d 迁移 / %d 恢复演练 / %d smoke / %d CI", report.Summary.Manifests, report.Summary.UATBundles, report.Summary.DoctorReports, report.Summary.MigrationReports, report.Summary.RestoreDrillReports, report.Summary.SmokeReports, report.Summary.CIReports)
	if !report.Pass {
		status = "critical"
		message = fmt.Sprintf("归档校验有 %d 个失败项。", report.Summary.Failures)
		action = "到备份中心处理失败项。"
	} else if report.Summary.Warnings > 0 {
		status = "warning"
		message = fmt.Sprintf("归档校验有 %d 个提醒项。", report.Summary.Warnings)
		action = "交付前到备份中心复核。"
	}
	if report.Summary.BackupManifests == 0 {
		evidence += " / 0 备份"
	} else {
		evidence += fmt.Sprintf(" / %d 备份", report.Summary.BackupManifests)
	}
	return UATDeliveryChecklistItem{
		Key:      "artifact_verification",
		Title:    "归档校验",
		Status:   status,
		Message:  message,
		Action:   action,
		Link:     "/admin/backups",
		Required: true,
		Evidence: evidence,
	}
}

func BuildUATHandoffGuide(items []UATDeliveryChecklistItem, summary UATDeliveryChecklistSummary, launch LaunchReadinessResponse, external ExternalServicesSnapshot) UATHandoffGuide {
	byKey := make(map[string]UATDeliveryChecklistItem, len(items))
	for _, item := range items {
		byKey[item.Key] = item
	}
	steps := []UATHandoffStep{
		buildHandoffStep("environment", "准备预生产环境", "运维", byKey, []string{"postgres", "deploy_assets", "backup", "security"}, "/admin/launch-readiness"),
		buildHandoffStep("sandbox", "补齐沙箱配置", "管理员", byKey, []string{"config_published", "external_requirements", "payment_guard", "model_guard"}, "/admin/external-services"),
		buildHandoffStep("workflow", "跑通核心演练", "测试", byKey, []string{"consistency", "uat_run"}, "/admin/uat"),
		buildHandoffStep("archive", "归档交付资料", "管理员", byKey, []string{"acceptance_bundle", "artifact_verification"}, "/admin/backups"),
	}
	applyLaunchFindingsToHandoff(steps, launch.Items)
	applyExternalFindingsToHandoff(steps, external.Services)

	status := "ready"
	title := "可交给小白管理员 UAT"
	message := "按交接步骤验收即可。"
	handoffCritical := countHandoffStepsByStatus(steps, "critical")
	handoffWarning := countHandoffStepsByStatus(steps, "warning")
	if summary.Critical > 0 || handoffCritical > 0 {
		status = "critical"
		title = "先处理阻断项"
		total := summary.Critical + handoffCritical
		message = fmt.Sprintf("还有 %d 个交接步骤有阻断，处理后再交付。", total)
	} else if summary.Warning > 0 || handoffWarning > 0 {
		status = "warning"
		title = "可交付，有提醒"
		total := summary.Warning + handoffWarning
		message = fmt.Sprintf("可进入 UAT，建议同步处理 %d 个提醒。", total)
	}

	nextAction := "下载验收包，并按页面顺序测试。"
	for _, step := range steps {
		if step.Status == "critical" || step.Status == "warning" {
			nextAction = step.Action
			break
		}
	}

	return UATHandoffGuide{
		Ready:      summary.Critical == 0 && handoffCritical == 0,
		Status:     status,
		Title:      title,
		Message:    message,
		NextAction: nextAction,
		Steps:      steps,
	}
}

func BuildUATOperatorRunbook() UATOperatorRunbook {
	sections := []UATOperatorRunbookSection{
		{
			Key:   "init",
			Title: "初始化环境",
			Goal:  "生成安全配置，确认域名和沙箱开关。",
			Commands: []string{
				"ENV_FILE=.env.preprod bash deploy/preprod.sh init-env",
				"chmod 600 .env.preprod",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh doctor",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh doctor-report",
			},
			Checks: []string{
				"APP_STORAGE_DRIVER=postgres",
				"JWT_SECRET 和 APP_CONFIG_ENCRYPTION_KEY 已替换",
				"CORS 是明确域名，不含 *",
				"支付和模型仍在沙箱或关闭生产调用",
			},
			Notes: []string{
				"不要直接复制 example 作为正式配置。",
				"doctor-report 会进入后台归档校验。",
			},
		},
		{
			Key:   "deploy",
			Title: "部署和迁移",
			Goal:  "启动预生产服务，确认数据库结构可用。",
			Commands: []string{
				"ENV_FILE=.env.preprod bash deploy/preprod.sh up",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh migrate",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh migrate-check",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh ps",
			},
			Checks: []string{
				"Postgres、API、Web、MinIO、Mailpit 已启动",
				"migrate-check 报告 mode 为 postgres-live",
				"迁移前已生成数据库安全备份",
			},
			Notes: []string{
				"开发机没有 Postgres 时可先跑 migrate-check-static。",
				"正式 UAT 前必须保留 live migrate-check 报告。",
			},
		},
		{
			Key:   "sandbox",
			Title: "沙箱联调",
			Goal:  "确认支付、模型、存储、通知只走测试链路。",
			Commands: []string{
				"ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> USER_TOKEN=<user-token> bash deploy/preprod.sh uat-smoke",
				"ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> bash deploy/preprod.sh uat-bundle",
			},
			Checks: []string{
				"后台外部服务联调页测试通过",
				"沙箱支付订单可模拟回调且幂等",
				"对象存储测试文件可写入并删除",
				"SMTP 使用 Mailpit 或沙箱邮箱",
			},
			Notes: []string{
				"不真实扣款，不调用生产模型，不发送商业短信。",
				"真实沙箱密钥到位后，先测试连接再跑 UAT。",
			},
		},
		{
			Key:   "backup",
			Title: "备份和恢复演练",
			Goal:  "确认出问题时能恢复，回滚命令清楚。",
			Commands: []string{
				"ENV_FILE=.env.preprod bash deploy/preprod.sh backup-all",
				"RESTORE_DRILL_CONFIRM=YES ENV_FILE=.env.preprod bash deploy/preprod.sh restore-drill backups/postgres-YYYYmmdd-HHMMSS.sql.gz",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh verify-artifacts",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh logs api",
			},
			Checks: []string{
				"备份 manifest 的大小和 SHA-256 通过",
				"恢复演练报告 pass=true",
				"归档校验没有失败项",
			},
			Notes: []string{
				"真实恢复必须使用 RESTORE_CONFIRM=YES。",
				"回滚前先 backup-all，保留恢复点。",
			},
		},
		{
			Key:   "uat",
			Title: "小白验收",
			Goal:  "管理员在后台完成最终验收和交付。",
			Commands: []string{
				"SKIP_DOCKER=false VERIFY_KEEP_SERVICES=true bash scripts/ci-local.sh",
				"ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION=true ENV_FILE=.env.preprod bash deploy/preprod.sh verify-artifacts",
			},
			Checks: []string{
				"UAT 面板一键演练通过",
				"交付清单没有阻断项",
				"普通用户访问管理员 API 返回 403",
				"桌面端和移动端页面无横向滚动",
			},
			Notes: []string{
				"本地无 Docker 时可先 SKIP_DOCKER=true，服务器必须跑真实 Docker/Compose。",
				"验收包应随 CI、smoke、迁移、恢复演练报告一起归档。",
			},
		},
	}
	return UATOperatorRunbook{
		Version:  "image-site-operator-runbook-v1",
		Title:    "预生产 UAT 操作手册",
		Message:  "按顺序执行即可完成测试/预生产交付。",
		Sections: sections,
		Safeguards: []string{
			"不真实扣款",
			"不调用生产模型",
			"不发送商业短信",
			"不上传真实隐私文件",
			"生产开关必须二次确认",
		},
		GeneratedAt: time.Now(),
	}
}

func BuildUATEvidenceMatrix(items []UATDeliveryChecklistItem, artifactVerification ArtifactVerificationResponse) []UATEvidenceMatrixItem {
	byKey := make(map[string]UATDeliveryChecklistItem, len(items))
	for _, item := range items {
		byKey[item.Key] = item
	}
	statusFromKeys := func(keys ...string) string {
		status := "ready"
		for _, key := range keys {
			item, ok := byKey[key]
			if !ok {
				continue
			}
			switch item.Status {
			case "critical":
				return "critical"
			case "warning":
				if status != "critical" {
					status = "warning"
				}
			case "info":
				if status == "ready" {
					status = "info"
				}
			}
		}
		return status
	}
	artifactStatus := "ready"
	if !artifactVerification.Pass {
		artifactStatus = "critical"
	} else if artifactVerification.Summary.Warnings > 0 {
		artifactStatus = "warning"
	}
	return []UATEvidenceMatrixItem{
		{
			Key:          "preprod_environment",
			Title:        "预生产环境",
			Status:       statusFromKeys("postgres", "deploy_assets", "security"),
			WhatItProves: "服务使用 Postgres、强密钥、明确域名和完整部署资产。",
			Page:         "/admin/launch-readiness",
			API:          "/api/admin/launch-readiness",
			EvidenceFiles: []string{
				"output/preprod-doctor-report-*.json",
				"output/preprod-migration-check-*.json",
			},
			Commands: []string{
				"ENV_FILE=.env.preprod bash deploy/preprod.sh doctor-report",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh migrate-check",
			},
			Checks:     []string{"doctor 报告 pass=true", "migrate-check 为 live 报告", "普通用户不能访问管理员 API"},
			NextAction: "先处理上线体检阻断项。",
		},
		{
			Key:          "sandbox_services",
			Title:        "真实沙箱服务",
			Status:       statusFromKeys("external_requirements", "payment_guard", "model_guard"),
			WhatItProves: "支付、模型、对象存储、SMTP 等服务只走沙箱或测试链路。",
			Page:         "/admin/external-services",
			API:          "/api/admin/external-services",
			EvidenceFiles: []string{
				"external-services-*.json",
				"output/preprod-uat-smoke-*.json",
			},
			Commands: []string{
				"ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> USER_TOKEN=<user-token> bash deploy/preprod.sh uat-smoke",
			},
			Checks:     []string{"沙箱支付回调验签通过", "对象存储测试写入后已删除", "模型不调用生产节点"},
			NextAction: "补齐外部服务接入清单并重新测试。",
		},
		{
			Key:          "core_workflow",
			Title:        "核心业务链路",
			Status:       statusFromKeys("consistency", "uat_run"),
			WhatItProves: "订单、积分、任务、作品、模型调用、通知和审计能串成闭环。",
			Page:         "/admin/uat",
			API:          "/api/admin/uat",
			EvidenceFiles: []string{
				"uat-panel-*.json",
				"acceptance-report-*.json",
			},
			Commands: []string{
				"VERIFY_KEEP_SERVICES=true bash scripts/verify-v1.sh",
			},
			Checks:     []string{"UAT 一键演练有 run_id", "一致性检查没有 critical", "支付重复回调不会重复入账"},
			NextAction: "运行一键演练并修复一致性问题。",
		},
		{
			Key:          "backup_restore",
			Title:        "备份和回滚",
			Status:       statusFromKeys("backup", "artifact_verification"),
			WhatItProves: "备份、恢复演练、归档校验和回滚材料可追溯。",
			Page:         "/admin/backups",
			API:          "/api/admin/artifacts/verification",
			EvidenceFiles: []string{
				"server/data/backups/*.manifest.json",
				"output/preprod-restore-drill-*.json",
				"output/preprod-artifact-check-*.json",
			},
			Commands: []string{
				"ENV_FILE=.env.preprod bash deploy/preprod.sh backup-all",
				"RESTORE_DRILL_CONFIRM=YES ENV_FILE=.env.preprod bash deploy/preprod.sh restore-drill backups/postgres-YYYYmmdd-HHMMSS.sql.gz",
				"ENV_FILE=.env.preprod bash deploy/preprod.sh verify-artifacts",
			},
			Checks:     []string{"manifest 大小和 SHA-256 匹配", "恢复演练 pass=true", "归档校验没有失败项"},
			NextAction: "先完成备份和只读恢复演练。",
		},
		{
			Key:          "uat_handoff",
			Title:        "UAT 交付资料",
			Status:       artifactStatus,
			WhatItProves: "小白管理员拿到验收包后能按证据、命令和页面完成复核。",
			Page:         "/admin/uat",
			API:          "/api/admin/uat/acceptance-bundle",
			EvidenceFiles: []string{
				"output/uat-acceptance-bundle-latest.json",
				"operator-handoff-*.json",
				"operator-runbook-*.json",
				"evidence-matrix-*.json",
			},
			Commands: []string{
				"ENV_FILE=.env.preprod ADMIN_TOKEN=<admin-token> bash deploy/preprod.sh uat-bundle",
				"ARTIFACT_CHECK_REQUIRE_LIVE_MIGRATION=true ENV_FILE=.env.preprod bash deploy/preprod.sh verify-artifacts",
			},
			Checks:     []string{"验收包包含十三类文件", "交接指南和操作手册存在", "证据矩阵覆盖核心链路"},
			NextAction: "下载验收包并随 smoke、CI、迁移和恢复演练报告一起归档。",
		},
	}
}

func applyLaunchFindingsToHandoff(steps []UATHandoffStep, items []LaunchReadinessItem) {
	environmentTitles := make([]string, 0)
	environmentWarnings := make([]string, 0)
	var criticalAction string
	var criticalLink string
	var warningAction string
	var warningLink string
	for _, item := range items {
		if item.Status != "critical" && item.Status != "warning" {
			continue
		}
		if item.Status == "critical" {
			environmentTitles = append(environmentTitles, item.Title)
			if criticalAction == "" {
				criticalAction = item.Action
			}
			if criticalLink == "" {
				criticalLink = item.Link
			}
			continue
		}
		if item.Module == "部署" || item.Module == "风控" {
			environmentWarnings = append(environmentWarnings, item.Title)
			if warningAction == "" {
				warningAction = item.Action
			}
			if warningLink == "" {
				warningLink = item.Link
			}
		}
	}
	if len(environmentTitles) > 0 {
		updateHandoffStep(steps, "environment", "critical", "待处理："+strings.Join(shortStringList(environmentTitles, 4), "、"), firstNonEmptyUAT(criticalAction, "处理上线体检阻断项。"), firstNonEmptyUAT(criticalLink, "/admin/launch-readiness"))
		return
	}
	if len(environmentWarnings) > 0 {
		updateHandoffStep(steps, "environment", "warning", "待处理："+strings.Join(shortStringList(environmentWarnings, 4), "、"), firstNonEmptyUAT(warningAction, "处理上线体检提醒项。"), firstNonEmptyUAT(warningLink, "/admin/launch-readiness"))
	}
}

func applyExternalFindingsToHandoff(steps []UATHandoffStep, services []ExternalServiceStatus) {
	blocking := make([]string, 0)
	warnings := make([]string, 0)
	for _, service := range services {
		status := externalServiceFindingStatus(service)
		if status == "critical" {
			blocking = append(blocking, service.Name)
			continue
		}
		if status == "warning" && missingExternalRequiredRequirementCount(service) > 0 {
			warnings = append(warnings, service.Name)
		}
	}
	if len(blocking) > 0 {
		updateHandoffStep(steps, "sandbox", "critical", "待处理："+strings.Join(shortStringList(blocking, 4), "、"), "按接入清单补齐沙箱字段。", "/admin/external-services")
		return
	}
	if len(warnings) > 0 {
		updateHandoffStep(steps, "sandbox", "warning", "待处理："+strings.Join(shortStringList(warnings, 4), "、"), "按接入清单补齐沙箱字段。", "/admin/external-services")
	}
}

func updateHandoffStep(steps []UATHandoffStep, key string, status string, message string, action string, link string) {
	for index := range steps {
		if steps[index].Key != key {
			continue
		}
		if statusRank(status) >= statusRank(steps[index].Status) {
			steps[index].Status = status
			steps[index].Message = message
			steps[index].Action = action
			steps[index].Link = link
		}
		return
	}
}

func statusRank(status string) int {
	switch status {
	case "critical":
		return 4
	case "warning":
		return 3
	case "info":
		return 2
	case "ready":
		return 1
	default:
		return 0
	}
}

func countHandoffStepsByStatus(steps []UATHandoffStep, status string) int {
	count := 0
	for _, step := range steps {
		if step.Status == status {
			count++
		}
	}
	return count
}

func shortStringList(values []string, limit int) []string {
	seen := map[string]bool{}
	result := make([]string, 0, limit)
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
		if limit > 0 && len(result) >= limit {
			break
		}
	}
	return result
}

func firstNonEmptyUAT(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func buildHandoffStep(key string, title string, owner string, items map[string]UATDeliveryChecklistItem, keys []string, defaultLink string) UATHandoffStep {
	status := "ready"
	message := "已就绪。"
	action := "继续下一步。"
	link := defaultLink
	pendingTitles := make([]string, 0)

	for _, itemKey := range keys {
		item, ok := items[itemKey]
		if !ok {
			continue
		}
		if item.Link != "" && link == defaultLink && item.Status != "ready" {
			link = item.Link
		}
		if item.Status == "critical" {
			status = "critical"
			pendingTitles = append(pendingTitles, item.Title)
			if item.Action != "" {
				action = item.Action
			}
			if item.Link != "" {
				link = item.Link
			}
			continue
		}
		if item.Status == "warning" && status != "critical" {
			status = "warning"
			pendingTitles = append(pendingTitles, item.Title)
			if item.Action != "" {
				action = item.Action
			}
			if item.Link != "" {
				link = item.Link
			}
			continue
		}
		if item.Status == "info" && status == "ready" {
			status = "info"
			if item.Action != "" {
				action = item.Action
			}
			if item.Message != "" {
				message = item.Message
			}
			if item.Link != "" {
				link = item.Link
			}
		}
	}

	if len(pendingTitles) > 0 {
		message = "待处理：" + strings.Join(pendingTitles, "、")
	}

	return UATHandoffStep{
		Key:     key,
		Title:   title,
		Owner:   owner,
		Status:  status,
		Message: message,
		Action:  action,
		Link:    link,
	}
}

func BuildUATConsistencyChecks(state RuntimeState, tasks []TaskRecord) []UATConsistencyCheck {
	checks := make([]UATConsistencyCheck, 0, 8)
	add := func(key, title, status, message string, count int) {
		checks = append(checks, UATConsistencyCheck{Key: key, Title: title, Status: status, Message: message, Count: count})
	}

	taskMap := make(map[int64]TaskRecord, len(tasks))
	for _, task := range tasks {
		taskMap[task.ID] = task
	}
	orderMap := make(map[string]RechargeOrderRecord, len(state.RechargeOrders))
	for _, order := range state.RechargeOrders {
		orderMap[order.OrderNo] = order
	}

	missingPaidTxn := 0
	for _, order := range state.RechargeOrders {
		if order.Status == "paid" && !walletTxnExists(state.WalletTransactions, "order", order.OrderNo) {
			missingPaidTxn++
		}
	}
	if missingPaidTxn == 0 {
		add("paid_order_wallet_txn", "已支付订单都有积分流水", "ready", "订单入账可追溯。", 0)
	} else {
		add("paid_order_wallet_txn", "已支付订单都有积分流水", "critical", "有订单缺少积分流水。", missingPaidTxn)
	}

	missingCallbackOrder := 0
	for _, item := range state.PaymentCallbacks {
		if item.OrderNo != "" {
			if _, ok := orderMap[item.OrderNo]; !ok {
				missingCallbackOrder++
			}
		}
	}
	if missingCallbackOrder == 0 {
		add("callback_order_exists", "支付回调能匹配订单", "ready", "回调记录可对账。", 0)
	} else {
		add("callback_order_exists", "支付回调能匹配订单", "warning", "存在找不到订单的回调。", missingCallbackOrder)
	}

	missingSignedCallback := 0
	paidOrdersWithCallback := 0
	signedCallbackOrders := map[string]bool{}
	for _, item := range state.PaymentCallbacks {
		if !item.Verified || item.OrderNo == "" {
			continue
		}
		if metadataBool(item.Metadata, "signature_verified") {
			signedCallbackOrders[item.OrderNo] = true
		}
	}
	for _, order := range state.RechargeOrders {
		if order.Status != "paid" {
			continue
		}
		paidOrdersWithCallback++
		if !signedCallbackOrders[order.OrderNo] {
			missingSignedCallback++
		}
	}
	if missingSignedCallback == 0 {
		add("payment_callback_signature", "支付回调已验签", "ready", "沙箱入账都有验签证据。", paidOrdersWithCallback)
	} else {
		add("payment_callback_signature", "支付回调已验签", "warning", "部分已支付订单缺少验签证据。", missingSignedCallback)
	}

	missingTaskTxn := 0
	for _, txn := range state.WalletTransactions {
		if txn.RefType != "task" || txn.RefID == "" {
			continue
		}
		id, _ := strconv.ParseInt(txn.RefID, 10, 64)
		if _, ok := taskMap[id]; !ok {
			missingTaskTxn++
		}
	}
	if missingTaskTxn == 0 {
		add("task_txn_exists", "任务扣费能匹配任务", "ready", "积分扣减可追溯。", 0)
	} else {
		add("task_txn_exists", "任务扣费能匹配任务", "warning", "存在找不到任务的流水。", missingTaskTxn)
	}

	missingImage := 0
	for _, task := range tasks {
		if task.Status == "succeeded" && firstTaskImageURL(task) == "" {
			missingImage++
		}
	}
	if missingImage == 0 {
		add("succeeded_task_has_work", "成功任务都有作品 URL", "ready", "作品保存链路正常。", 0)
	} else {
		add("succeeded_task_has_work", "成功任务都有作品 URL", "critical", "成功任务缺少作品地址。", missingImage)
	}

	missingModelTask := 0
	for _, call := range state.ModelCalls {
		if call.TaskID > 0 {
			if _, ok := taskMap[call.TaskID]; !ok {
				missingModelTask++
			}
		}
	}
	if missingModelTask == 0 {
		add("model_call_task_exists", "模型记录能匹配任务", "ready", "模型调用可追踪。", 0)
	} else {
		add("model_call_task_exists", "模型记录能匹配任务", "warning", "存在找不到任务的模型记录。", missingModelTask)
	}

	negativeWallets := 0
	for _, wallet := range state.Wallets {
		if wallet.Balance < 0 || wallet.FrozenBalance < 0 {
			negativeWallets++
		}
	}
	if negativeWallets == 0 {
		add("wallet_non_negative", "钱包余额不为负", "ready", "积分账务状态正常。", 0)
	} else {
		add("wallet_non_negative", "钱包余额不为负", "critical", "存在负余额钱包。", negativeWallets)
	}

	return checks
}

func metadataBool(metadata map[string]interface{}, key string) bool {
	if metadata == nil {
		return false
	}
	switch value := metadata[key].(type) {
	case bool:
		return value
	case string:
		return strings.EqualFold(strings.TrimSpace(value), "true")
	default:
		return false
	}
}

func BuildUATAcceptanceReport(config PublicSiteConfig, lifecycle ConfigLifecycleStatus, state RuntimeState, tasks []TaskRecord, stateStore *RuntimeStateStore, persistedRunGroups ...[]UATRunRecord) UATAcceptanceReport {
	now := time.Now()
	launch := BuildLaunchReadinessResponse(config, lifecycle, state.ExternalServiceTests)
	stateStoreDriver := ""
	if stateStore != nil {
		stateStoreDriver = stateStore.DriverName()
	}
	panel := BuildUATPanel(config, lifecycle, state, tasks, stateStoreDriver, persistedRunGroups...)
	persistence := BuildPersistenceHealth(lifecycle, state, tasks, stateStore)
	externalServices := BuildExternalServicesSnapshot(config, state.ExternalServiceTests, firstRechargeOrders(state.RechargeOrders, 10))
	artifactVerification := BuildArtifactVerification(nil)
	panel.ArtifactVerification = artifactVerification
	blocking := make([]UATAcceptanceFinding, 0)
	warnings := make([]UATAcceptanceFinding, 0)

	addFinding := func(finding UATAcceptanceFinding) {
		switch finding.Status {
		case "critical":
			blocking = append(blocking, finding)
		case "warning":
			warnings = append(warnings, finding)
		}
	}

	for _, item := range launch.Items {
		addFinding(UATAcceptanceFinding{
			Source:  "launch",
			Module:  item.Module,
			Title:   item.Title,
			Status:  item.Status,
			Message: item.Description,
			Action:  item.Action,
			Link:    item.Link,
		})
	}
	for _, item := range panel.Items {
		addFinding(UATAcceptanceFinding{
			Source:  "uat",
			Module:  item.Module,
			Title:   item.Title,
			Status:  item.Status,
			Message: item.Message,
			Action:  item.Action,
			Link:    item.Link,
		})
	}
	for _, item := range panel.Consistency {
		addFinding(UATAcceptanceFinding{
			Source:  "consistency",
			Module:  "一致性",
			Title:   item.Title,
			Status:  item.Status,
			Message: item.Message,
			Action:  "修复后重新检查。",
			Count:   item.Count,
		})
	}
	for _, item := range panel.DeliveryChecklist {
		addFinding(UATAcceptanceFinding{
			Source:  "delivery",
			Module:  "交付",
			Title:   item.Title,
			Status:  item.Status,
			Message: item.Message,
			Action:  item.Action,
			Link:    item.Link,
		})
	}
	for _, item := range persistence.Items {
		addFinding(UATAcceptanceFinding{
			Source:  "persistence",
			Module:  item.Module,
			Title:   item.Title,
			Status:  item.Status,
			Message: item.Message,
			Action:  item.Action,
			Count:   item.Count,
		})
	}
	for _, service := range externalServices.Services {
		status := externalServiceFindingStatus(service)
		if status == "ready" || status == "info" {
			continue
		}
		addFinding(UATAcceptanceFinding{
			Source:  "external_services",
			Module:  service.Category,
			Title:   service.Name,
			Status:  status,
			Message: service.Message,
			Action:  externalServiceFindingAction(service),
			Link:    "/admin/external-services",
		})
	}
	for _, check := range artifactVerification.Failed {
		addFinding(UATAcceptanceFinding{
			Source:  "artifact_verification",
			Module:  "归档",
			Title:   check.Name,
			Status:  "critical",
			Message: firstNonEmptyUAT(check.Message, check.NextAction, check.File),
			Action:  "到备份中心处理归档失败项。",
			Link:    "/admin/backups",
		})
	}
	for _, check := range artifactVerification.Warnings {
		addFinding(UATAcceptanceFinding{
			Source:  "artifact_verification",
			Module:  "归档",
			Title:   check.Name,
			Status:  "warning",
			Message: firstNonEmptyUAT(check.Message, check.NextAction, check.File),
			Action:  "到备份中心复核归档提醒。",
			Link:    "/admin/backups",
		})
	}

	ready := len(blocking) == 0
	verdict := "可进入小白管理员 UAT。"
	if !ready {
		verdict = "仍有阻断项，处理后再交付 UAT。"
	} else if len(warnings) > 0 {
		verdict = "可进入 UAT，建议同步处理提醒项。"
	}

	return UATAcceptanceReport{
		FileName:             "uat-acceptance-" + now.Format("20060102-150405") + ".json",
		Ready:                ready,
		Verdict:              verdict,
		Environment:          AppEnv(),
		StorageDriver:        CurrentStorageDriver(),
		StateStoreDriver:     stateStoreDriver,
		GeneratedAt:          now,
		Launch:               launch,
		UAT:                  panel,
		Persistence:          persistence,
		ExternalServices:     externalServices,
		ArtifactVerification: artifactVerification,
		Blocking:             blocking,
		Warnings:             warnings,
		NextActions:          buildAcceptanceNextActions(blocking, warnings),
	}
}

func BuildUATAcceptanceBundle(config PublicSiteConfig, lifecycle ConfigLifecycleStatus, state RuntimeState, tasks []TaskRecord, stateStore *RuntimeStateStore, persistedRunGroups ...[]UATRunRecord) UATAcceptanceBundle {
	acceptance := BuildUATAcceptanceReport(config, lifecycle, state, tasks, stateStore, persistedRunGroups...)
	now := acceptance.GeneratedAt
	artifactID := "uat-bundle-" + now.Format("20060102-150405")
	textReport := BuildUATReportText(acceptance.UAT)
	files := []UATAcceptanceBundleFile{
		uatBundleFile(acceptance.FileName, "acceptance-report", "application/json", "机器可读验收结论、阻断项、提醒项和下一步动作。", acceptance),
		uatBundleFile("uat-report-"+now.Format("20060102-150405")+".txt", "human-report", "text/plain", "给小白管理员阅读的短版验收报告。", textReport),
		uatBundleFile("launch-readiness-"+now.Format("20060102-150405")+".json", "launch-readiness", "application/json", "上线体检状态与待处理项。", acceptance.Launch),
		uatBundleFile("persistence-health-"+now.Format("20060102-150405")+".json", "persistence-health", "application/json", "Postgres、配置版本、UAT 归档和备份状态。", acceptance.Persistence),
		uatBundleFile("external-services-"+now.Format("20060102-150405")+".json", "external-services", "application/json", "支付、模型、存储、通知和监控的沙箱联调诊断。", acceptance.ExternalServices),
		uatBundleFile("sandbox-credential-matrix-"+now.Format("20060102-150405")+".json", "sandbox-credential-matrix", "application/json", "真实沙箱服务接入前需要准备的字段、填写入口和敏感项。", acceptance.ExternalServices.SandboxCredentialMatrix),
		uatBundleFile("sandbox-handoff-"+now.Format("20060102-150405")+".json", "sandbox-handoff", "application/json", "真实沙箱密钥接入前的待提供清单、填写入口和本地兜底说明。", acceptance.ExternalServices.SandboxCredentialHandoff),
		uatBundleFile("artifact-verification-"+now.Format("20060102-150405")+".json", "artifact-verification", "application/json", "验收包、备份 manifest、恢复演练和 smoke 报告归档校验。", acceptance.ArtifactVerification),
		uatBundleFile("delivery-checklist-"+now.Format("20060102-150405")+".json", "delivery-checklist", "application/json", "交付给小白管理员 UAT 前的必做清单。", acceptance.UAT.DeliveryChecklist),
		uatBundleFile("operator-handoff-"+now.Format("20060102-150405")+".json", "operator-handoff", "application/json", "给小白管理员的交接步骤、负责人和下一步动作。", acceptance.UAT.OperatorHandoff),
		uatBundleFile("operator-runbook-"+now.Format("20060102-150405")+".json", "operator-runbook", "application/json", "给小白管理员和运维照着执行的预生产命令手册。", acceptance.UAT.OperatorRunbook),
		uatBundleFile("evidence-matrix-"+now.Format("20060102-150405")+".json", "evidence-matrix", "application/json", "每条核心验收要求对应的页面、命令和证据文件。", acceptance.UAT.EvidenceMatrix),
		uatBundleFile("uat-panel-"+now.Format("20060102-150405")+".json", "uat-panel", "application/json", "UAT 面板清单、一致性检查和最近演练记录。", acceptance.UAT),
	}
	bundleSize := 0
	for _, file := range files {
		bundleSize += file.SizeBytes
	}
	manifest := UATAcceptanceBundleManifest{
		ArtifactID:       artifactID,
		Version:          "image-site-uat-bundle-v1",
		AppName:          config.AppName,
		Environment:      acceptance.Environment,
		StorageDriver:    acceptance.StorageDriver,
		StateStoreDriver: acceptance.StateStoreDriver,
		ConfigVersion:    lifecycle.Version,
		Ready:            acceptance.Ready,
		Verdict:          acceptance.Verdict,
		ArtifactCount:    len(files),
		BundleSizeBytes:  bundleSize,
		GeneratedAt:      now,
		Safeguards: []string{
			"不真实扣款",
			"不调用生产模型",
			"不发送商业短信",
			"不上传真实隐私文件",
			"管理员接口需要管理员权限",
		},
		RequiredOperatorChecks: []string{
			"确认测试域名和 CORS 已替换为预生产域名",
			"确认支付、模型、对象存储、SMTP 仍处于沙箱或测试模式",
			"确认沙箱接入参数矩阵已列出后台字段、服务器变量和敏感项",
			"确认真实沙箱待提供清单已复核，缺失项已分配给后台或服务器配置",
			"确认 UAT 一键演练已完成并导出本验收包",
			"确认备份和回滚命令已在服务器演练",
			"确认验收证据矩阵覆盖环境、沙箱、核心链路、备份和交付资料",
		},
	}
	return UATAcceptanceBundle{
		FileName:    artifactID + ".json",
		Ready:       acceptance.Ready,
		Verdict:     acceptance.Verdict,
		Manifest:    manifest,
		Files:       files,
		NextActions: acceptance.NextActions,
		GeneratedAt: now,
	}
}

func BuildExternalServicesSnapshot(config PublicSiteConfig, tests []ExternalServiceTestRecord, orders []RechargeOrderRecord) ExternalServicesSnapshot {
	center := BuildExternalServicesCenterResponse(config, tests, orders)
	summary := ExternalServicesSnapshotSummary{
		RecentTests:   len(center.RecentTests),
		SandboxOrders: len(center.SandboxOrders),
		Total:         len(center.Services),
	}
	for _, service := range center.Services {
		missingRequired := missingExternalRequiredRequirementCount(service)
		summary.MissingRequired += missingRequired
		switch service.Status {
		case "ready":
			summary.Ready++
		case "blocked":
			summary.Blocked++
		default:
			summary.Warning++
		}
		if service.Configured {
			summary.Configured++
		}
		if service.Sandbox {
			summary.Sandbox++
		}
		if service.ProductionBlocked {
			summary.ProductionBlocked++
		}
		if service.LastTestAt == nil {
			summary.Untested++
		}
	}
	return ExternalServicesSnapshot{
		Summary:                  summary,
		Services:                 center.Services,
		SandboxCredentialMatrix:  center.SandboxCredentialMatrix,
		SandboxCredentialHandoff: center.SandboxCredentialHandoff,
		RecentTests:              center.RecentTests,
		SandboxOrders:            center.SandboxOrders,
		GeneratedAt:              time.Now(),
	}
}

func externalServiceFindingStatus(service ExternalServiceStatus) string {
	if service.Status == "blocked" {
		return "critical"
	}
	if service.Status != "ready" {
		return "warning"
	}
	if missingExternalRequiredRequirementCount(service) > 0 {
		return "warning"
	}
	if service.LastTestAt == nil {
		return "warning"
	}
	return "ready"
}

func externalServiceFindingAction(service ExternalServiceStatus) string {
	if missing := missingExternalRequirementLabels(service); len(missing) > 0 {
		return "补齐：" + strings.Join(missing, "、")
	}
	if !service.Configured {
		return "在配置中心补齐后重新测试。"
	}
	if service.LastTestAt == nil {
		return "在外部服务联调页执行一次测试。"
	}
	if service.ProductionBlocked {
		return "保持沙箱保护并确认测试结果。"
	}
	return "继续 UAT 验收。"
}

func missingExternalRequirementLabels(service ExternalServiceStatus) []string {
	labels := make([]string, 0)
	for _, item := range service.Requirements {
		if item.Required && item.Status == "missing" {
			labels = append(labels, item.Label)
		}
	}
	sort.Strings(labels)
	return labels
}

func uatBundleFile(fileName string, kind string, contentType string, description string, content interface{}) UATAcceptanceBundleFile {
	return UATAcceptanceBundleFile{
		FileName:    fileName,
		Kind:        kind,
		ContentType: contentType,
		Description: description,
		SizeBytes:   uatBundleContentSize(content),
		Content:     content,
	}
}

func uatBundleContentSize(content interface{}) int {
	if text, ok := content.(string); ok {
		return len([]byte(text))
	}
	data, err := json.Marshal(content)
	if err != nil {
		return 0
	}
	return len(data)
}

func (s *BusinessStateStore) RunUATScenario(config PublicSiteConfig, taskRepo TaskRepository, actor string, ip string) map[string]interface{} {
	runID := "uat-" + time.Now().Format("20060102150405")
	resolution := config.OperationsSettings.Generation.DefaultResolution
	if resolution == "" {
		resolution = "1024x1024"
	}
	amount := config.OperationsSettings.Billing.MinRechargeAmount
	if amount < 30 {
		amount = 30
	}
	result := s.RunSandboxWorkflow(2, "", amount, CreateTaskRequest{
		TaskType:      "image_generate",
		Prompt:        "[UAT:" + runID + "] 验收生成一张清晰的商品海报",
		GenerateCount: 1,
		Resolution:    resolution,
	}, config, taskRepo, actor, ip)

	order, _ := result["order"].(RechargeOrderRecord)
	task, _ := result["task"].(TaskRecord)
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}
	task.Metadata["uat_run"] = true
	task.Metadata["uat_run_id"] = runID
	task.Metadata["order_no"] = order.OrderNo
	task.Metadata["created_by"] = actor
	task = taskRepo.UpdateTask(task)
	taggedOrder := s.TagUATRun(runID, order.OrderNo, task.ID, actor, ip)
	if taggedOrder.OrderNo != "" {
		order = taggedOrder
	}
	record := UATRunRecord{
		RunID:     runID,
		OrderNo:   order.OrderNo,
		TaskID:    task.ID,
		Status:    task.Status,
		WorkURL:   firstTaskImageURL(task),
		Message:   "订单、积分、任务、作品链路演练",
		CreatedAt: task.CreatedAt,
	}
	if err := s.RecordUATRun(record, actor, ip); err != nil {
		result["uat_run_persisted"] = false
		result["uat_run_persist_warning"] = sanitizeUATPersistenceError(err)
	} else {
		result["uat_run_persisted"] = true
	}
	result["order"] = order
	result["task"] = task
	result["run_id"] = runID
	result["message"] = "UAT 演练完成，测试订单、积分、任务、作品、通知和审计已生成。"
	return result
}

func (s *BusinessStateStore) TagUATRun(runID string, orderNo string, taskID int64, actor string, ip string) RechargeOrderRecord {
	if actor == "" {
		actor = "管理员"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	var tagged RechargeOrderRecord
	now := time.Now()
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for index, order := range state.RechargeOrders {
			if order.OrderNo == orderNo {
				if order.Metadata == nil {
					order.Metadata = map[string]interface{}{}
				}
				order.Metadata["uat_run"] = true
				order.Metadata["uat_run_id"] = runID
				state.RechargeOrders[index] = order
				tagged = order
				break
			}
		}
		for index, task := range state.Tasks {
			if task.ID == taskID {
				if task.Metadata == nil {
					task.Metadata = map[string]interface{}{}
				}
				task.Metadata["uat_run"] = true
				task.Metadata["uat_run_id"] = runID
				task.Metadata["order_no"] = orderNo
				state.Tasks[index] = task
				break
			}
		}
		for index, item := range state.PaymentCallbacks {
			if item.OrderNo == orderNo {
				if item.Metadata == nil {
					item.Metadata = map[string]interface{}{}
				}
				item.Metadata["uat_run"] = true
				item.Metadata["uat_run_id"] = runID
				state.PaymentCallbacks[index] = item
			}
		}
		for index, item := range state.ModelCalls {
			if item.TaskID == taskID {
				if item.Metadata == nil {
					item.Metadata = map[string]interface{}{}
				}
				item.Metadata["uat_run"] = true
				item.Metadata["uat_run_id"] = runID
				state.ModelCalls[index] = item
			}
		}
		for index, item := range state.Notifications {
			if metadataInt64(item.Metadata, "task_id") == taskID {
				if item.Metadata == nil {
					item.Metadata = map[string]interface{}{}
				}
				item.Metadata["uat_run"] = true
				item.Metadata["uat_run_id"] = runID
				state.Notifications[index] = item
			}
		}
		for index, item := range state.ExternalServiceTests {
			if metadataInt64(item.Metadata, "task_id") == taskID || metadataString(item.Metadata, "order_no") == orderNo {
				if item.Metadata == nil {
					item.Metadata = map[string]interface{}{}
				}
				item.Metadata["uat_run"] = true
				item.Metadata["uat_run_id"] = runID
				state.ExternalServiceTests[index] = item
			}
		}
		state.OperationLogs = append([]OperationLogRecord{{
			ID:        nextOperationLogID(state.OperationLogs),
			Actor:     actor,
			Action:    "完成 UAT 演练 " + runID,
			Module:    "UAT 验收",
			IP:        ip,
			CreatedAt: now,
		}}, state.OperationLogs...)
		trimRuntimeCollections(state)
	})
	return tagged
}

func (s *BusinessStateStore) CleanupUATData(tasks []TaskRecord, actor string, ip string) (UATCleanupResult, []int64) {
	if actor == "" {
		actor = "管理员"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	result := UATCleanupResult{}
	taskIDs := make(map[int64]bool)
	orderNos := make(map[string]bool)
	runIDs := make(map[string]bool)
	for _, task := range tasks {
		if isUATMetadata(task.Metadata) || strings.Contains(task.Prompt, "[UAT:") {
			taskIDs[task.ID] = true
			if orderNo := metadataString(task.Metadata, "order_no"); orderNo != "" {
				orderNos[orderNo] = true
			}
			if runID := metadataString(task.Metadata, "uat_run_id"); runID != "" {
				runIDs[runID] = true
			} else if runID := extractUATRunID(task.Prompt); runID != "" {
				runIDs[runID] = true
			}
		}
	}
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for _, order := range state.RechargeOrders {
			if isUATMetadata(order.Metadata) {
				orderNos[order.OrderNo] = true
				if runID := metadataString(order.Metadata, "uat_run_id"); runID != "" {
					runIDs[runID] = true
				}
			}
		}
		for _, task := range state.Tasks {
			if isUATMetadata(task.Metadata) || strings.Contains(task.Prompt, "[UAT:") {
				taskIDs[task.ID] = true
				if orderNo := metadataString(task.Metadata, "order_no"); orderNo != "" {
					orderNos[orderNo] = true
				}
				if runID := metadataString(task.Metadata, "uat_run_id"); runID != "" {
					runIDs[runID] = true
				} else if runID := extractUATRunID(task.Prompt); runID != "" {
					runIDs[runID] = true
				}
			}
		}

		nextOrders := make([]RechargeOrderRecord, 0, len(state.RechargeOrders))
		for _, order := range state.RechargeOrders {
			if orderNos[order.OrderNo] {
				result.RemovedOrders++
				continue
			}
			nextOrders = append(nextOrders, order)
		}
		state.RechargeOrders = nextOrders

		nextTasks := make([]TaskRecord, 0, len(state.Tasks))
		for _, task := range state.Tasks {
			if taskIDs[task.ID] {
				result.RemovedTasks++
				continue
			}
			nextTasks = append(nextTasks, task)
		}
		state.Tasks = nextTasks

		walletDeltaByUser := map[int64]float64{}
		nextTxns := make([]WalletTransactionRecord, 0, len(state.WalletTransactions))
		for _, txn := range state.WalletTransactions {
			remove := false
			if txn.RefType == "order" && orderNos[txn.RefID] {
				remove = true
			}
			if txn.RefType == "task" {
				id, _ := strconv.ParseInt(txn.RefID, 10, 64)
				if taskIDs[id] {
					remove = true
				}
			}
			if remove {
				walletDeltaByUser[txn.UserID] += txn.Amount
				result.RestoredCredits += -txn.Amount
				result.RemovedTransactions++
				continue
			}
			nextTxns = append(nextTxns, txn)
		}
		state.WalletTransactions = nextTxns
		for userID, delta := range walletDeltaByUser {
			if delta > 0 {
				state.Wallets = debitWallet(state.Wallets, userID, delta)
			}
			if delta < 0 {
				state.Wallets = creditWallet(state.Wallets, userID, -delta)
			}
		}

		nextCallbacks := make([]PaymentCallbackRecord, 0, len(state.PaymentCallbacks))
		for _, item := range state.PaymentCallbacks {
			if orderNos[item.OrderNo] || isUATMetadata(item.Metadata) {
				result.RemovedPaymentCallbacks++
				continue
			}
			nextCallbacks = append(nextCallbacks, item)
		}
		state.PaymentCallbacks = nextCallbacks

		nextModelCalls := make([]ModelCallRecord, 0, len(state.ModelCalls))
		for _, item := range state.ModelCalls {
			if taskIDs[item.TaskID] || isUATMetadata(item.Metadata) {
				result.RemovedModelCalls++
				continue
			}
			nextModelCalls = append(nextModelCalls, item)
		}
		state.ModelCalls = nextModelCalls

		nextNotifications := make([]NotificationRecord, 0, len(state.Notifications))
		for _, item := range state.Notifications {
			if taskIDs[metadataInt64(item.Metadata, "task_id")] || isUATMetadata(item.Metadata) {
				result.RemovedNotifications++
				continue
			}
			nextNotifications = append(nextNotifications, item)
		}
		state.Notifications = nextNotifications

		nextTests := make([]ExternalServiceTestRecord, 0, len(state.ExternalServiceTests))
		for _, item := range state.ExternalServiceTests {
			if taskIDs[metadataInt64(item.Metadata, "task_id")] || orderNos[metadataString(item.Metadata, "order_no")] || isUATMetadata(item.Metadata) {
				result.RemovedStorageTests++
				continue
			}
			nextTests = append(nextTests, item)
		}
		state.ExternalServiceTests = nextTests

		state.OperationLogs = append([]OperationLogRecord{{
			ID:        nextOperationLogID(state.OperationLogs),
			Actor:     actor,
			Action:    fmt.Sprintf("清理 UAT 测试数据：订单 %d，任务 %d，流水 %d", result.RemovedOrders, len(taskIDs), result.RemovedTransactions),
			Module:    "UAT 验收",
			IP:        ip,
			CreatedAt: time.Now(),
		}}, state.OperationLogs...)
		trimRuntimeCollections(state)
	})
	deletedTaskIDs := make([]int64, 0, len(taskIDs))
	for id := range taskIDs {
		deletedTaskIDs = append(deletedTaskIDs, id)
	}
	result.RemovedTasks = len(deletedTaskIDs)
	if err := s.MarkUATRunsCleaned(stringBoolMapKeys(runIDs), actor, ip); err != nil {
		result.ArchiveWarning = sanitizeUATPersistenceError(err)
		result.Message = "UAT 测试数据已清理，审计日志已保留，归档状态更新需稍后复查。"
	} else {
		result.ArchiveUpdated = len(runIDs) > 0
		result.Message = "UAT 测试数据已清理，审计日志和验收归档已保留。"
	}
	return result, deletedTaskIDs
}

func (s *BusinessStateStore) RepairPaidOrderLedger(actor string, ip string) UATRepairResult {
	if actor == "" {
		actor = "管理员"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	result := UATRepairResult{OrderNos: []string{}}
	now := time.Now()
	_ = s.stateStore.Update(func(state *RuntimeState) {
		for _, order := range state.RechargeOrders {
			if order.Status != "paid" || walletTxnExists(state.WalletTransactions, "order", order.OrderNo) {
				continue
			}
			state.Wallets = creditWallet(state.Wallets, order.UserID, order.Credits)
			state.WalletTransactions = append([]WalletTransactionRecord{{
				ID:        state.WalletTxnNextID,
				UserID:    order.UserID,
				Type:      "recharge",
				RefType:   "order",
				RefID:     order.OrderNo,
				Amount:    order.Credits,
				Balance:   walletBalance(state.Wallets, order.UserID),
				Remark:    "UAT 修复已支付订单流水 " + order.OrderNo,
				CreatedAt: now,
			}}, state.WalletTransactions...)
			state.WalletTxnNextID++
			result.FixedOrders++
			result.OrderNos = append(result.OrderNos, order.OrderNo)
		}
		if result.FixedOrders > 0 {
			state.OperationLogs = append([]OperationLogRecord{{
				ID:        nextOperationLogID(state.OperationLogs),
				Actor:     actor,
				Action:    fmt.Sprintf("UAT 修复账务流水：%d 笔订单", result.FixedOrders),
				Module:    "UAT 验收",
				IP:        ip,
				CreatedAt: now,
			}}, state.OperationLogs...)
			trimRuntimeCollections(state)
		}
	})
	if result.FixedOrders == 0 {
		result.Message = "没有需要修复的账务异常。"
	} else {
		result.Message = fmt.Sprintf("已补齐 %d 笔已支付订单的积分流水。", result.FixedOrders)
	}
	return result
}

func BuildRecentUATRuns(state RuntimeState, tasks []TaskRecord, limit int) []UATRunRecord {
	runs := make([]UATRunRecord, 0)
	for _, task := range tasks {
		runID := metadataString(task.Metadata, "uat_run_id")
		if runID == "" && strings.Contains(task.Prompt, "[UAT:") {
			runID = extractUATRunID(task.Prompt)
		}
		if runID == "" {
			continue
		}
		runs = append(runs, UATRunRecord{
			RunID:     runID,
			OrderNo:   metadataString(task.Metadata, "order_no"),
			TaskID:    task.ID,
			Status:    task.Status,
			WorkURL:   firstTaskImageURL(task),
			Message:   "订单、积分、任务、作品链路演练",
			CreatedAt: task.CreatedAt,
		})
		if len(runs) >= limit {
			return runs
		}
	}
	return runs
}

func MergeUATRuns(current []UATRunRecord, persisted []UATRunRecord, limit int) []UATRunRecord {
	if limit <= 0 {
		limit = 6
	}
	byKey := map[string]UATRunRecord{}
	add := func(record UATRunRecord) {
		key := record.RunID
		if key == "" {
			key = fmt.Sprintf("task-%d-order-%s", record.TaskID, record.OrderNo)
		}
		if key == "task-0-order-" {
			return
		}
		existing, ok := byKey[key]
		if !ok || shouldReplaceUATRun(existing, record) {
			byKey[key] = record
		}
	}
	for _, record := range persisted {
		add(record)
	}
	for _, record := range current {
		add(record)
	}
	result := make([]UATRunRecord, 0, len(byKey))
	for _, record := range byKey {
		result = append(result, record)
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	if len(result) > limit {
		return result[:limit]
	}
	return result
}

func shouldReplaceUATRun(existing UATRunRecord, candidate UATRunRecord) bool {
	if candidate.Status == "cleaned" && existing.Status != "cleaned" {
		return true
	}
	if candidate.WorkURL != "" && existing.WorkURL == "" {
		return true
	}
	if candidate.Message != "" && existing.Message == "" {
		return true
	}
	return candidate.CreatedAt.After(existing.CreatedAt)
}

func (s *BusinessStateStore) RecordUATRun(record UATRunRecord, actor string, ip string) error {
	if s == nil || s.stateStore == nil || s.stateStore.db == nil {
		return nil
	}
	if record.RunID == "" {
		return nil
	}
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}
	if record.Status == "" {
		record.Status = "created"
	}
	if record.Message == "" {
		record.Message = "订单、积分、任务、作品链路演练"
	}
	if actor == "" {
		actor = "管理员"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	if err := s.prepareUATRunsTable(); err != nil {
		return err
	}
	summary := map[string]interface{}{
		"run_id":     record.RunID,
		"order_no":   record.OrderNo,
		"task_id":    record.TaskID,
		"status":     record.Status,
		"work_url":   record.WorkURL,
		"message":    record.Message,
		"created_at": record.CreatedAt,
	}
	report := map[string]interface{}{
		"format":       "image-site-uat-run-v1",
		"record":       summary,
		"actor":        actor,
		"ip":           ip,
		"state_store":  s.stateStore.DriverName(),
		"storage":      CurrentStorageDriver(),
		"generated_at": time.Now(),
	}
	summaryJSON, err := json.Marshal(summary)
	if err != nil {
		return err
	}
	reportJSON, err := json.Marshal(report)
	if err != nil {
		return err
	}
	_, err = s.stateStore.db.Exec(`
		INSERT INTO app_uat_runs (run_id, status, summary, report, actor, ip, created_at)
		VALUES ($1, $2, $3::jsonb, $4::jsonb, $5, $6, $7)
		ON CONFLICT (run_id)
		DO UPDATE SET
			status = EXCLUDED.status,
			summary = EXCLUDED.summary,
			report = EXCLUDED.report,
			actor = EXCLUDED.actor,
			ip = EXCLUDED.ip
	`, record.RunID, record.Status, string(summaryJSON), string(reportJSON), actor, ip, record.CreatedAt)
	return err
}

func (s *BusinessStateStore) MarkUATRunsCleaned(runIDs []string, actor string, ip string) error {
	if s == nil || s.stateStore == nil || s.stateStore.db == nil || len(runIDs) == 0 {
		return nil
	}
	if actor == "" {
		actor = "管理员"
	}
	if ip == "" {
		ip = "127.0.0.1"
	}
	if err := s.prepareUATRunsTable(); err != nil {
		return err
	}
	cleanup := map[string]interface{}{
		"actor":      actor,
		"ip":         ip,
		"cleaned_at": time.Now(),
		"message":    "UAT 测试数据已清理，验收记录保留。",
	}
	cleanupJSON, err := json.Marshal(cleanup)
	if err != nil {
		return err
	}
	args := make([]interface{}, 0, len(runIDs)+1)
	args = append(args, string(cleanupJSON))
	placeholders := make([]string, 0, len(runIDs))
	seen := map[string]bool{}
	for _, id := range runIDs {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		args = append(args, id)
		placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
	}
	if len(placeholders) == 0 {
		return nil
	}
	query := fmt.Sprintf(`
		UPDATE app_uat_runs
		SET status = 'cleaned',
		    cleaned_at = NOW(),
		    report = jsonb_set(COALESCE(report, '{}'::jsonb), '{cleanup}', $1::jsonb, true)
		WHERE run_id IN (%s)
	`, strings.Join(placeholders, ","))
	_, err = s.stateStore.db.Exec(query, args...)
	return err
}

func (s *BusinessStateStore) ListPersistedUATRuns(limit int) []UATRunRecord {
	if s == nil || s.stateStore == nil || s.stateStore.db == nil {
		return nil
	}
	if limit <= 0 {
		limit = 6
	}
	if err := s.prepareUATRunsTable(); err != nil {
		return nil
	}
	rows, err := s.stateStore.db.Query(`
		SELECT run_id, status, summary, created_at
		FROM app_uat_runs
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil
	}
	defer rows.Close()
	result := make([]UATRunRecord, 0, limit)
	for rows.Next() {
		record := UATRunRecord{}
		var summaryBytes []byte
		if err := rows.Scan(&record.RunID, &record.Status, &summaryBytes, &record.CreatedAt); err != nil {
			continue
		}
		var summary map[string]interface{}
		_ = json.Unmarshal(summaryBytes, &summary)
		record.OrderNo = metadataString(summary, "order_no")
		record.TaskID = metadataInt64(summary, "task_id")
		record.WorkURL = metadataString(summary, "work_url")
		record.Message = metadataString(summary, "message")
		if record.Message == "" {
			if record.Status == "cleaned" {
				record.Message = "测试数据已清理，验收记录已归档。"
			} else {
				record.Message = "订单、积分、任务、作品链路演练"
			}
		}
		result = append(result, record)
	}
	return result
}

func (s *BusinessStateStore) prepareUATRunsTable() error {
	if s == nil || s.stateStore == nil || s.stateStore.db == nil {
		return nil
	}
	if _, err := s.stateStore.db.Exec(`
		CREATE TABLE IF NOT EXISTS app_uat_runs (
			id BIGSERIAL PRIMARY KEY,
			run_id TEXT UNIQUE NOT NULL,
			status TEXT NOT NULL DEFAULT 'created',
			summary JSONB NOT NULL DEFAULT '{}'::jsonb,
			report JSONB NOT NULL DEFAULT '{}'::jsonb,
			actor TEXT,
			ip TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			cleaned_at TIMESTAMPTZ
		)
	`); err != nil {
		return err
	}
	_, err := s.stateStore.db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_app_uat_runs_created_at ON app_uat_runs(created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_app_uat_runs_status_created_at ON app_uat_runs(status, created_at DESC);
	`)
	return err
}

func stringBoolMapKeys(values map[string]bool) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		if key != "" {
			result = append(result, key)
		}
	}
	sort.Strings(result)
	return result
}

func sanitizeUATPersistenceError(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	if strings.Contains(message, "://") || strings.Contains(strings.ToLower(message), "password") {
		return "验收归档暂时不可用，请检查数据库迁移。"
	}
	if len(message) > 120 {
		message = message[:120]
	}
	return message
}

func BuildUATReportText(panel UATPanelResponse) string {
	var builder strings.Builder
	builder.WriteString("像素工坊 UAT 验收报告\n")
	builder.WriteString("环境：" + panel.Environment + "\n")
	builder.WriteString("存储：" + panel.StorageDriver + " / " + panel.StateStoreDriver + "\n")
	builder.WriteString(fmt.Sprintf("配置版本：v%d\n", panel.ConfigVersion))
	builder.WriteString(fmt.Sprintf("结果：就绪 %d，需处理 %d，阻断 %d\n", panel.Summary.Ready, panel.Summary.Warning, panel.Summary.Critical))
	builder.WriteString(fmt.Sprintf("归档校验：%s，manifest %d，备份 %d，验收包 %d，迁移 %d，恢复演练 %d，smoke %d，CI %d\n", artifactVerificationText(panel.ArtifactVerification), panel.ArtifactVerification.Summary.Manifests, panel.ArtifactVerification.Summary.BackupManifests, panel.ArtifactVerification.Summary.UATBundles, panel.ArtifactVerification.Summary.MigrationReports, panel.ArtifactVerification.Summary.RestoreDrillReports, panel.ArtifactVerification.Summary.SmokeReports, panel.ArtifactVerification.Summary.CIReports))
	builder.WriteString("\n核心检查：\n")
	for _, item := range panel.Items {
		builder.WriteString(fmt.Sprintf("- [%s] %s：%s\n", item.Status, item.Title, item.Message))
	}
	builder.WriteString("\n一致性：\n")
	for _, item := range panel.Consistency {
		builder.WriteString(fmt.Sprintf("- [%s] %s：%s\n", item.Status, item.Title, item.Message))
	}
	builder.WriteString("\n交接步骤：\n")
	for _, item := range panel.OperatorHandoff.Steps {
		builder.WriteString(fmt.Sprintf("- [%s] %s（%s）：%s\n", item.Status, item.Title, item.Owner, item.Message))
	}
	if len(panel.ArtifactVerification.Failed) > 0 || len(panel.ArtifactVerification.Warnings) > 0 {
		builder.WriteString("\n归档提醒：\n")
		for _, item := range panel.ArtifactVerification.Failed {
			builder.WriteString(fmt.Sprintf("- [critical] %s：%s\n", item.Name, firstNonEmptyUAT(item.Message, item.NextAction, item.File)))
		}
		for _, item := range panel.ArtifactVerification.Warnings {
			builder.WriteString(fmt.Sprintf("- [warning] %s：%s\n", item.Name, firstNonEmptyUAT(item.Message, item.NextAction, item.File)))
		}
	}
	builder.WriteString("下一步：" + panel.OperatorHandoff.NextAction + "\n")
	builder.WriteString("\n说明：本报告仅用于测试/预生产，不触发真实扣款、生产模型或商业短信。\n")
	return builder.String()
}

func artifactVerificationText(report ArtifactVerificationResponse) string {
	if !report.Pass {
		return fmt.Sprintf("需处理 %d 项", report.Summary.Failures)
	}
	if report.Summary.Warnings > 0 {
		return fmt.Sprintf("有提醒 %d 项", report.Summary.Warnings)
	}
	return "通过"
}

func summarizeUATItems(items []UATCheckItem, consistency []UATConsistencyCheck) UATSummary {
	summary := UATSummary{}
	for _, item := range items {
		switch item.Status {
		case "ready":
			summary.Ready++
		case "critical":
			summary.Critical++
		case "info":
			summary.Info++
		default:
			summary.Warning++
		}
	}
	for _, item := range consistency {
		switch item.Status {
		case "ready":
			summary.Ready++
		case "critical":
			summary.Critical++
		case "info":
			summary.Info++
		default:
			summary.Warning++
		}
	}
	summary.Total = summary.Ready + summary.Warning + summary.Critical + summary.Info
	return summary
}

func summarizeUATDeliveryChecklist(items []UATDeliveryChecklistItem) UATDeliveryChecklistSummary {
	summary := UATDeliveryChecklistSummary{Total: len(items)}
	for _, item := range items {
		switch item.Status {
		case "ready":
			summary.Ready++
		case "critical":
			summary.Critical++
		case "info":
			summary.Info++
		default:
			summary.Warning++
		}
	}
	return summary
}

func countUATConsistencyByStatus(items []UATConsistencyCheck, status string) int {
	count := 0
	for _, item := range items {
		if item.Status == status {
			count++
		}
	}
	return count
}

func latestTestTime(tests []ExternalServiceTestRecord, services ...string) *time.Time {
	for _, service := range services {
		if record, ok := latestExternalServiceTestByService(tests, service); ok {
			return &record.CreatedAt
		}
	}
	return nil
}

func hasWalletTransaction(items []WalletTransactionRecord, refType string) bool {
	for _, item := range items {
		if item.RefType == refType {
			return true
		}
	}
	return false
}

func walletTxnExists(items []WalletTransactionRecord, refType string, refID string) bool {
	for _, item := range items {
		if item.RefType == refType && item.RefID == refID {
			return true
		}
	}
	return false
}

func buildAcceptanceNextActions(blocking []UATAcceptanceFinding, warnings []UATAcceptanceFinding) []string {
	seen := map[string]bool{}
	actions := make([]string, 0, 8)
	collect := func(items []UATAcceptanceFinding) {
		for _, item := range items {
			action := strings.TrimSpace(item.Action)
			if action == "" || seen[action] {
				continue
			}
			seen[action] = true
			actions = append(actions, action)
			if len(actions) >= 8 {
				return
			}
		}
	}
	collect(blocking)
	if len(actions) < 8 {
		collect(warnings)
	}
	return actions
}

func isUATMetadata(metadata map[string]interface{}) bool {
	if metadata == nil {
		return false
	}
	if metadataString(metadata, "uat_run_id") != "" {
		return true
	}
	switch value := metadata["uat_run"].(type) {
	case bool:
		return value
	case string:
		return value == "true" || value == "1"
	default:
		return false
	}
}

func extractUATRunID(prompt string) string {
	start := strings.Index(prompt, "[UAT:")
	if start < 0 {
		return ""
	}
	start += len("[UAT:")
	end := strings.Index(prompt[start:], "]")
	if end < 0 {
		return ""
	}
	return prompt[start : start+end]
}
