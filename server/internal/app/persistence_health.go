package app

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type PersistenceHealthSummary struct {
	Ready    int `json:"ready"`
	Warning  int `json:"warning"`
	Critical int `json:"critical"`
	Info     int `json:"info"`
	Total    int `json:"total"`
}

type PersistenceHealthItem struct {
	Key        string   `json:"key"`
	Module     string   `json:"module"`
	Title      string   `json:"title"`
	Status     string   `json:"status"`
	Mode       string   `json:"mode"`
	ModeLabel  string   `json:"mode_label"`
	Message    string   `json:"message"`
	Action     string   `json:"action"`
	Count      int      `json:"count"`
	Required   bool     `json:"required"`
	TableNames []string `json:"table_names,omitempty"`
}

type PersistenceTableCheck struct {
	Name   string `json:"name"`
	Exists bool   `json:"exists"`
	Source string `json:"source"`
}

type PersistenceHealthResponse struct {
	Environment      string                   `json:"environment"`
	StorageDriver    string                   `json:"storage_driver"`
	StateStoreDriver string                   `json:"state_store_driver"`
	ConfigStorage    string                   `json:"config_storage"`
	ProductionSafe   bool                     `json:"production_safe"`
	Summary          PersistenceHealthSummary `json:"summary"`
	Items            []PersistenceHealthItem  `json:"items"`
	Tables           []PersistenceTableCheck  `json:"tables"`
	GeneratedAt      time.Time                `json:"generated_at"`
}

func BuildPersistenceHealth(lifecycle ConfigLifecycleStatus, state RuntimeState, tasks []TaskRecord, stateStore *RuntimeStateStore) PersistenceHealthResponse {
	state.Tasks = tasks
	storageDriver := CurrentStorageDriver()
	stateStoreDriver := "unknown"
	if stateStore != nil {
		stateStoreDriver = stateStore.DriverName()
	}
	isPostgres := storageDriver == "postgres" && stateStoreDriver == "postgres-jsonb"
	tables := checkPersistenceTables(stateStore)
	missingRequiredTables := countMissingRequiredTables(tables)
	stateGuardConstraintCount := countStateGuardConstraints(stateStore)
	stateGuardConstraintTotal := len(persistenceStateGuardConstraints())
	missingStateGuardConstraints := stateGuardConstraintTotal - stateGuardConstraintCount

	items := make([]PersistenceHealthItem, 0, 8)
	add := func(item PersistenceHealthItem) {
		items = append(items, item)
	}

	driverStatus := "warning"
	driverMessage := "本地开发仍可使用 JSON 文件。"
	driverAction := "预生产切换 APP_STORAGE_DRIVER=postgres。"
	if isPostgres {
		driverStatus = "ready"
		driverMessage = "运行数据默认写入 Postgres。"
		driverAction = "继续 UAT 验收。"
	} else if IsReleaseEnv() {
		driverStatus = "critical"
		driverMessage = "当前不是 Postgres 持久化。"
		driverAction = "预生产必须使用 Postgres。"
	}
	add(PersistenceHealthItem{
		Key:       "runtime_driver",
		Module:    "运行",
		Title:     "存储驱动",
		Status:    driverStatus,
		Mode:      stateStoreDriver,
		ModeLabel: persistenceModeLabel(stateStoreDriver),
		Message:   driverMessage,
		Action:    driverAction,
		Required:  true,
	})

	schemaStatus := "warning"
	schemaMessage := "未连接 Postgres，本地按迁移文件检查。"
	if stateStore != nil && stateStore.db != nil {
		if missingRequiredTables == 0 {
			schemaStatus = "ready"
			schemaMessage = "核心迁移表已存在。"
		} else {
			schemaStatus = "critical"
			schemaMessage = fmt.Sprintf("缺少 %d 张核心表。", missingRequiredTables)
		}
	}
	add(PersistenceHealthItem{
		Key:        "schema_tables",
		Module:     "数据库",
		Title:      "核心表结构",
		Status:     schemaStatus,
		Mode:       "postgres-schema",
		ModeLabel:  "Postgres 表",
		Message:    schemaMessage,
		Action:     "执行 server/migrations 下的 SQL。",
		Required:   true,
		TableNames: persistenceRequiredTables(),
	})

	stateGuardStatus := "warning"
	stateGuardMessage := "未连接 Postgres，本地按迁移文件检查状态约束。"
	stateGuardAction := "执行迁移后运行 migrate-check。"
	if stateStore != nil && stateStore.db != nil {
		if missingStateGuardConstraints <= 0 {
			stateGuardStatus = "ready"
			stateGuardMessage = "订单、任务、回调、模型、通知和 UAT 状态约束已就绪。"
			stateGuardAction = "继续沙箱联调。"
		} else {
			stateGuardStatus = "critical"
			stateGuardMessage = fmt.Sprintf("缺少 %d 个核心状态约束。", missingStateGuardConstraints)
		}
	} else if stateGuardConstraintCount < stateGuardConstraintTotal {
		if IsReleaseEnv() {
			stateGuardStatus = "critical"
		}
		stateGuardMessage = "迁移文件缺少核心状态约束。"
	}
	add(PersistenceHealthItem{
		Key:       "state_machine_guards",
		Module:    "数据库",
		Title:     "状态机约束",
		Status:    stateGuardStatus,
		Mode:      modeForPostgresMode(isPostgres, "postgres-constraints", "migration-file"),
		ModeLabel: modeLabelForPostgresMode(isPostgres, "Postgres 约束", "迁移文件"),
		Message:   stateGuardMessage,
		Action:    stateGuardAction,
		Count:     stateGuardConstraintCount,
		Required:  true,
		TableNames: []string{
			"app_tasks",
			"app_recharge_orders",
			"app_payment_callbacks",
			"app_external_service_tests",
			"app_model_calls",
			"app_notifications",
			"app_uat_runs",
		},
	})

	configStatus := "warning"
	configMessage := "配置生命周期使用本地文件。"
	if lifecycle.Storage == "postgres" {
		configStatus = "ready"
		configMessage = "配置草稿、发布、版本和审计进入 Postgres。"
	} else if IsReleaseEnv() {
		configStatus = "critical"
		configMessage = "预生产配置生命周期不能只存本地文件。"
	}
	add(PersistenceHealthItem{
		Key:       "config_lifecycle",
		Module:    "配置",
		Title:     "配置版本",
		Status:    configStatus,
		Mode:      lifecycle.Storage,
		ModeLabel: persistenceModeLabel(lifecycle.Storage),
		Message:   configMessage,
		Action:    "发布一次配置并确认版本历史。",
		Count:     lifecycle.Version,
		Required:  true,
		TableNames: []string{
			"app_site_config_active",
			"app_site_config_drafts",
			"app_site_config_versions",
			"app_site_config_audit_logs",
		},
	})

	add(PersistenceHealthItem{
		Key:       "task_records",
		Module:    "任务",
		Title:     "会话与任务",
		Status:    statusForPostgresMode(isPostgres),
		Mode:      modeForPostgresMode(isPostgres, "postgres-tables", "json-file"),
		ModeLabel: modeLabelForPostgresMode(isPostgres, "Postgres 表", "本地 JSON"),
		Message:   messageForPostgresMode(isPostgres, "会话、消息和任务使用独立表。", "本地开发任务写入 JSON 文件。"),
		Action:    "预生产确认任务列表可查询。",
		Count:     len(tasks),
		Required:  true,
		TableNames: []string{
			"app_conversations",
			"app_conversation_messages",
			"app_tasks",
		},
	})

	businessCount := len(state.UserProfiles) + len(state.Wallets) + len(state.RechargeOrders) + len(state.WalletTransactions) + len(state.PaymentCallbacks) + len(state.ModelCalls) + len(state.Notifications) + len(state.AgentProfiles) + len(state.OperationLogs)
	add(PersistenceHealthItem{
		Key:       "business_runtime_document",
		Module:    "业务",
		Title:     "业务运行状态",
		Status:    statusForPostgresMode(isPostgres),
		Mode:      modeForPostgresMode(isPostgres, "postgres-jsonb-plus-projection", "json-file"),
		ModeLabel: modeLabelForPostgresMode(isPostgres, "Postgres JSONB + 投影表", "本地 JSON"),
		Message:   messageForPostgresMode(isPostgres, "V1 业务状态写入 JSONB，并同步投影到订单、积分、回调、模型、通知和审计表。", "本地开发使用 JSON 文件，预生产需切 Postgres。"),
		Action:    "UAT 后检查投影表行数与报告一致。",
		Count:     businessCount,
		Required:  true,
		TableNames: []string{
			"app_runtime_documents",
			"app_recharge_orders",
			"app_wallet_transactions",
			"app_payment_callbacks",
			"app_model_calls",
			"app_notifications",
			"app_operation_logs",
		},
	})

	externalTestCount := countPostgresRows(stateStore, "app_external_service_tests")
	add(PersistenceHealthItem{
		Key:       "external_service_tests",
		Module:    "外部服务",
		Title:     "联调记录",
		Status:    statusForPostgresMode(isPostgres),
		Mode:      modeForPostgresMode(isPostgres, "postgres-table", "runtime-state"),
		ModeLabel: modeLabelForPostgresMode(isPostgres, "Postgres 表", "运行状态"),
		Message:   messageForPostgresMode(isPostgres, "支付、模型、存储和通知联调记录可按表查询。", "本地只保留在运行状态里。"),
		Action:    "在外部服务联调页至少执行一次测试。",
		Count:     externalTestCount,
		Required:  true,
		TableNames: []string{
			"app_external_service_tests",
		},
	})

	signedCallbackCount := countSignedPaymentCallbacks(stateStore, state.PaymentCallbacks)
	signatureStatus := "warning"
	signatureMessage := "本地尚未形成支付回调验签证据。"
	signatureAction := "到外部服务联调页创建沙箱单并模拟回调。"
	if signedCallbackCount > 0 {
		signatureStatus = "ready"
		signatureMessage = "支付回调验签证据可查询。"
		signatureAction = "继续 UAT 对账。"
	} else if IsReleaseEnv() {
		signatureStatus = "critical"
		signatureMessage = "预生产缺少支付回调验签证据。"
	}
	add(PersistenceHealthItem{
		Key:       "payment_callback_signature",
		Module:    "支付",
		Title:     "回调验签证据",
		Status:    signatureStatus,
		Mode:      modeForPostgresMode(isPostgres, "postgres-jsonb-index", "runtime-state"),
		ModeLabel: modeLabelForPostgresMode(isPostgres, "Postgres JSONB 索引", "运行状态"),
		Message:   signatureMessage,
		Action:    signatureAction,
		Count:     signedCallbackCount,
		Required:  true,
		TableNames: []string{
			"app_payment_callbacks",
		},
	})

	uatCount := countPostgresRows(stateStore, "app_uat_runs")
	add(PersistenceHealthItem{
		Key:       "uat_archive",
		Module:    "UAT",
		Title:     "验收归档",
		Status:    statusForPostgresMode(isPostgres),
		Mode:      modeForPostgresMode(isPostgres, "postgres-table", "runtime-state"),
		ModeLabel: modeLabelForPostgresMode(isPostgres, "Postgres 表", "运行状态"),
		Message:   messageForPostgresMode(isPostgres, "UAT 演练记录可长期留档。", "本地只做演练，不作为正式留档。"),
		Action:    "交付前导出 JSON 验收报告。",
		Count:     uatCount,
		Required:  true,
		TableNames: []string{
			"app_uat_runs",
		},
	})

	backupCount := 0
	backupStatus := "warning"
	backupMessage := "备份目录未验证。"
	if backups, err := ListLocalBackups(); err == nil {
		backupCount = len(backups)
		if ensureWritableDir(localBackupDirPath()) {
			backupStatus = "ready"
			backupMessage = "备份目录可写，快照可用于迁移和回滚。"
		}
	}
	add(PersistenceHealthItem{
		Key:       "backup_snapshots",
		Module:    "备份",
		Title:     "备份快照",
		Status:    backupStatus,
		Mode:      "filesystem",
		ModeLabel: "文件快照",
		Message:   backupMessage,
		Action:    "交付前执行 backup-all 或后台创建备份。",
		Count:     backupCount,
		Required:  true,
	})

	guardStatus := "ready"
	guardMessage := "生产开关受保护。"
	if IsReleaseEnv() && (!isPostgres || missingRequiredTables > 0 || missingStateGuardConstraints > 0) {
		guardStatus = "critical"
		guardMessage = "预生产持久化未达标。"
	}
	add(PersistenceHealthItem{
		Key:       "preprod_guard",
		Module:    "安全",
		Title:     "预生产保护",
		Status:    guardStatus,
		Mode:      "runtime-policy",
		ModeLabel: "环境约束",
		Message:   guardMessage,
		Action:    "真实服务接入前保持沙箱。",
		Required:  true,
	})

	summary := summarizePersistenceItems(items)
	return PersistenceHealthResponse{
		Environment:      AppEnv(),
		StorageDriver:    storageDriver,
		StateStoreDriver: stateStoreDriver,
		ConfigStorage:    lifecycle.Storage,
		ProductionSafe:   summary.Critical == 0,
		Summary:          summary,
		Items:            items,
		Tables:           tables,
		GeneratedAt:      time.Now(),
	}
}

func persistenceRequiredTables() []string {
	return []string{
		"app_conversations",
		"app_conversation_messages",
		"app_tasks",
		"app_runtime_documents",
		"app_users",
		"app_wallets",
		"app_wallet_transactions",
		"app_recharge_orders",
		"app_works",
		"app_payment_callbacks",
		"app_external_service_tests",
		"app_model_calls",
		"app_notifications",
		"app_operation_logs",
		"app_site_config_active",
		"app_site_config_drafts",
		"app_site_config_versions",
		"app_site_config_audit_logs",
		"app_uat_runs",
	}
}

func persistenceStateGuardConstraints() []string {
	return []string{
		"app_tasks_status_check",
		"app_wallets_balance_nonnegative_check",
		"app_recharge_orders_status_check",
		"app_recharge_orders_amount_positive_check",
		"app_payment_callbacks_status_check",
		"app_payment_callbacks_mode_check",
		"app_external_service_tests_status_check",
		"app_model_calls_status_check",
		"app_model_calls_mode_check",
		"app_notifications_status_check",
		"app_uat_runs_status_check",
	}
}

func checkPersistenceTables(stateStore *RuntimeStateStore) []PersistenceTableCheck {
	required := persistenceRequiredTables()
	result := make([]PersistenceTableCheck, 0, len(required))
	if stateStore == nil || stateStore.db == nil {
		source := "migration-file"
		if !fileExists("server/migrations/001_app_runtime.sql") || !fileExists("server/migrations/002_v1_business_core.sql") || !fileExists("server/migrations/003_uat_preprod.sql") {
			source = "missing-migration-file"
		}
		for _, table := range required {
			result = append(result, PersistenceTableCheck{Name: table, Exists: source == "migration-file", Source: source})
		}
		return result
	}
	for _, table := range required {
		result = append(result, PersistenceTableCheck{
			Name:   table,
			Exists: postgresTableExists(stateStore.db, table),
			Source: "postgres",
		})
	}
	return result
}

func postgresTableExists(db *sql.DB, table string) bool {
	var exists bool
	err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1
			FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = $1
		)
	`, table).Scan(&exists)
	return err == nil && exists
}

func countPostgresRows(stateStore *RuntimeStateStore, table string) int {
	if stateStore == nil || stateStore.db == nil || !allowedPersistenceCountTable(table) {
		return 0
	}
	var count int
	err := stateStore.db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}

func countStateGuardConstraints(stateStore *RuntimeStateStore) int {
	names := persistenceStateGuardConstraints()
	if stateStore == nil || stateStore.db == nil {
		content := readPersistenceMigrationFile("server/migrations/004_preprod_state_guards.sql")
		count := 0
		for _, name := range names {
			if strings.Contains(content, name) {
				count++
			}
		}
		return count
	}
	count := 0
	for _, name := range names {
		var exists bool
		err := stateStore.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = $1)`, name).Scan(&exists)
		if err == nil && exists {
			count++
		}
	}
	return count
}

func readPersistenceMigrationFile(path string) string {
	if filepath.IsAbs(path) {
		bytes, err := os.ReadFile(path)
		if err == nil {
			return string(bytes)
		}
		return ""
	}
	candidates := []string{
		path,
		filepath.Join("..", path),
		filepath.Join("..", "..", path),
		filepath.Join("..", "..", "..", path),
	}
	for _, candidate := range candidates {
		bytes, err := os.ReadFile(candidate)
		if err == nil {
			return string(bytes)
		}
	}
	return ""
}

func countSignedPaymentCallbacks(stateStore *RuntimeStateStore, callbacks []PaymentCallbackRecord) int {
	if stateStore != nil && stateStore.db != nil {
		var count int
		err := stateStore.db.QueryRow(`
			SELECT COUNT(*)
			FROM app_payment_callbacks
			WHERE verified = TRUE
			  AND metadata->>'signature_verified' = 'true'
		`).Scan(&count)
		if err == nil {
			return count
		}
	}
	count := 0
	for _, item := range callbacks {
		if item.Verified && metadataBool(item.Metadata, "signature_verified") {
			count++
		}
	}
	return count
}

func allowedPersistenceCountTable(table string) bool {
	for _, item := range persistenceRequiredTables() {
		if item == table {
			return true
		}
	}
	return false
}

func countMissingRequiredTables(tables []PersistenceTableCheck) int {
	missing := 0
	for _, table := range tables {
		if table.Source == "postgres" && !table.Exists {
			missing++
		}
	}
	return missing
}

func summarizePersistenceItems(items []PersistenceHealthItem) PersistenceHealthSummary {
	summary := PersistenceHealthSummary{Total: len(items)}
	for _, item := range items {
		switch item.Status {
		case "ready":
			summary.Ready++
		case "critical":
			summary.Critical++
		case "warning":
			summary.Warning++
		default:
			summary.Info++
		}
	}
	return summary
}

func statusForPostgresMode(isPostgres bool) string {
	if isPostgres {
		return "ready"
	}
	if IsReleaseEnv() {
		return "critical"
	}
	return "warning"
}

func modeForPostgresMode(isPostgres bool, postgresMode string, localMode string) string {
	if isPostgres {
		return postgresMode
	}
	return localMode
}

func modeLabelForPostgresMode(isPostgres bool, postgresLabel string, localLabel string) string {
	if isPostgres {
		return postgresLabel
	}
	return localLabel
}

func messageForPostgresMode(isPostgres bool, postgresMessage string, localMessage string) string {
	if isPostgres {
		return postgresMessage
	}
	return localMessage
}

func persistenceModeLabel(mode string) string {
	switch mode {
	case "postgres":
		return "Postgres"
	case "postgres-jsonb":
		return "Postgres JSONB"
	case "local-file":
		return "本地文件"
	case "json-file", "json":
		return "本地 JSON"
	case "":
		return "未设置"
	default:
		return mode
	}
}
