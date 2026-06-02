package app

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ArtifactVerificationSummary struct {
	Manifests           int `json:"manifests"`
	BackupManifests     int `json:"backup_manifests"`
	UATBundles          int `json:"uat_bundles"`
	DoctorReports       int `json:"doctor_reports"`
	MigrationReports    int `json:"migration_reports"`
	RestoreDrillReports int `json:"restore_drill_reports"`
	SmokeReports        int `json:"smoke_reports"`
	CIReports           int `json:"ci_reports"`
	Warnings            int `json:"warnings"`
	Failures            int `json:"failures"`
}

type ArtifactVerificationDirectories struct {
	OutputDirs []string `json:"output_dirs"`
	BackupDirs []string `json:"backup_dirs"`
}

type ArtifactVerificationCheck struct {
	Name           string   `json:"name"`
	OK             bool     `json:"ok"`
	Warning        bool     `json:"warning,omitempty"`
	Message        string   `json:"message,omitempty"`
	File           string   `json:"file,omitempty"`
	Kind           string   `json:"kind,omitempty"`
	ExpectedSize   int64    `json:"expected_size,omitempty"`
	ActualSize     int64    `json:"actual_size,omitempty"`
	ExpectedSHA256 string   `json:"expected_sha256,omitempty"`
	ActualSHA256   string   `json:"actual_sha256,omitempty"`
	ArtifactCount  int      `json:"artifact_count,omitempty"`
	Missing        []string `json:"missing,omitempty"`
	HandoffStatus  string   `json:"handoff_status,omitempty"`
	NextAction     string   `json:"next_action,omitempty"`
	Ready          bool     `json:"ready,omitempty"`
}

type ArtifactVerificationResponse struct {
	Kind          string                          `json:"kind"`
	Pass          bool                            `json:"pass"`
	Summary       ArtifactVerificationSummary     `json:"summary"`
	Directories   ArtifactVerificationDirectories `json:"directories"`
	ManifestKinds []string                        `json:"manifest_kinds"`
	Checks        []ArtifactVerificationCheck     `json:"checks"`
	Failed        []ArtifactVerificationCheck     `json:"failed"`
	Warnings      []ArtifactVerificationCheck     `json:"warnings"`
	Safeguards    []string                        `json:"safeguards"`
	GeneratedAt   time.Time                       `json:"generated_at"`
}

type localArtifactManifest struct {
	Kind      string `json:"kind"`
	Project   string `json:"project,omitempty"`
	EnvFile   string `json:"env_file,omitempty"`
	File      string `json:"file"`
	SizeBytes int64  `json:"size_bytes"`
	SHA256    string `json:"sha256"`
	CreatedAt string `json:"created_at"`
}

func localArtifactOutputDirPath() string {
	return envOr("APP_ARTIFACT_DIR", "../output")
}

func localArtifactBackupDirPaths() []string {
	candidates := []string{
		envOr("APP_ARTIFACT_BACKUP_DIR", "../backups"),
		localBackupDirPath(),
	}
	return uniqueNonEmptyStrings(candidates)
}

func BuildArtifactVerification(currentBundle *UATAcceptanceBundle) ArtifactVerificationResponse {
	outputDirs := uniqueNonEmptyStrings([]string{localArtifactOutputDirPath()})
	backupDirs := localArtifactBackupDirPaths()
	allDirs := uniqueNonEmptyStrings(append(append([]string{}, outputDirs...), backupDirs...))
	files := collectArtifactFiles(allDirs)

	checks := make([]ArtifactVerificationCheck, 0, 64)
	add := func(check ArtifactVerificationCheck) {
		checks = append(checks, check)
	}
	okCheck := func(name string, ok bool, patch ArtifactVerificationCheck) {
		patch.Name = name
		patch.OK = ok
		add(patch)
	}
	warnCheck := func(name string, message string) {
		add(ArtifactVerificationCheck{Name: name, OK: true, Warning: true, Message: message})
	}

	manifestFiles := filterArtifactFiles(files, func(file string) bool {
		return strings.HasSuffix(file, ".manifest.json")
	})
	sort.Strings(manifestFiles)
	manifestKinds := map[string]bool{}
	backupManifestCount := 0
	if len(manifestFiles) == 0 {
		warnCheck("artifact manifests exist", "没有找到 manifest。正式交付前建议先导出验收包并创建备份。")
	}
	for _, manifestFile := range manifestFiles {
		checkArtifactManifest(manifestFile, &backupManifestCount, manifestKinds, add)
	}

	if backupManifestCount > 0 {
		okCheck("backup manifests exist", true, ArtifactVerificationCheck{ArtifactCount: backupManifestCount})
	} else if EnvBool("APP_ARTIFACT_REQUIRE_BACKUP", false) {
		okCheck("backup manifests exist", false, ArtifactVerificationCheck{Message: "交付前需要至少一份备份 manifest。"})
	} else {
		warnCheck("backup manifests exist", "未找到备份 manifest；正式 UAT 前建议先创建备份。")
	}

	if currentBundle != nil {
		checkUATBundleLike("current uat bundle", bundleToMap(*currentBundle), true, add)
	}

	bundleFiles := filterArtifactFiles(files, func(file string) bool {
		name := filepath.Base(file)
		return strings.HasPrefix(name, "uat-acceptance-bundle") && strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".manifest.json")
	})
	sort.Strings(bundleFiles)
	if len(bundleFiles) == 0 {
		warnCheck("saved uat acceptance bundle exists", "未找到服务器归档的验收包；可先下载验收包或运行 uat-bundle。")
	}
	for _, bundleFile := range bundleFiles {
		payload, err := readJSONMap(bundleFile)
		if err != nil {
			okCheck("uat bundle readable: "+displayArtifactPath(bundleFile), false, ArtifactVerificationCheck{Message: err.Error(), File: displayArtifactPath(bundleFile)})
			continue
		}
		checkUATBundleLike("uat bundle: "+displayArtifactPath(bundleFile), payload, false, add)
	}

	doctorFiles := filterArtifactFiles(files, func(file string) bool {
		name := filepath.Base(file)
		return strings.HasPrefix(name, "preprod-doctor-report") && strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".manifest.json")
	})
	sort.Strings(doctorFiles)
	if len(doctorFiles) == 0 {
		if EnvBool("APP_ARTIFACT_REQUIRE_DOCTOR", false) {
			okCheck("preprod doctor report exists", false, ArtifactVerificationCheck{Message: "正式交付前需要跑 doctor-report。"})
		} else {
			warnCheck("preprod doctor report exists", "未找到预生产体检报告；正式 UAT 前建议运行 doctor-report。")
		}
	} else {
		checkDoctorReports(doctorFiles, add)
	}

	migrationFiles := filterArtifactFiles(files, func(file string) bool {
		name := filepath.Base(file)
		return strings.HasPrefix(name, "preprod-migration-check") && strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".manifest.json")
	})
	sort.Strings(migrationFiles)
	if len(migrationFiles) == 0 {
		if EnvBool("APP_ARTIFACT_REQUIRE_MIGRATION", false) {
			okCheck("preprod migration report exists", false, ArtifactVerificationCheck{Message: "正式交付前需要跑 migrate-check。"})
		} else {
			warnCheck("preprod migration report exists", "未找到 Postgres 迁移体检报告；正式 UAT 前建议运行 migrate-check。")
		}
	} else {
		checkMigrationReports(migrationFiles, add)
	}

	restoreDrillFiles := filterArtifactFiles(files, func(file string) bool {
		name := filepath.Base(file)
		return strings.HasPrefix(name, "preprod-restore-drill") && strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".manifest.json")
	})
	sort.Strings(restoreDrillFiles)
	if len(restoreDrillFiles) == 0 {
		if EnvBool("APP_ARTIFACT_REQUIRE_RESTORE_DRILL", false) {
			okCheck("preprod restore drill report exists", false, ArtifactVerificationCheck{Message: "正式交付前需要跑 restore-drill。"})
		} else {
			warnCheck("preprod restore drill report exists", "未找到恢复演练报告；正式 UAT 前建议运行 restore-drill。")
		}
	} else {
		checkRestoreDrillReports(restoreDrillFiles, add)
	}

	smokeFiles := filterArtifactFiles(files, func(file string) bool {
		name := filepath.Base(file)
		return strings.HasPrefix(name, "preprod-uat-smoke") && strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".manifest.json")
	})
	sort.Strings(smokeFiles)
	if len(smokeFiles) == 0 {
		if EnvBool("APP_ARTIFACT_REQUIRE_SMOKE", false) {
			okCheck("preprod uat smoke report exists", false, ArtifactVerificationCheck{Message: "正式交付前需要跑 uat-smoke。"})
		} else {
			warnCheck("preprod uat smoke report exists", "未找到 smoke 报告；正式 UAT 前建议运行 uat-smoke。")
		}
	} else {
		checkSmokeReports(smokeFiles, add)
	}

	ciFiles := filterArtifactFiles(files, func(file string) bool {
		name := filepath.Base(file)
		return strings.HasPrefix(name, "ci-local-report") && strings.HasSuffix(name, ".json") && !strings.HasSuffix(name, ".manifest.json")
	})
	sort.Strings(ciFiles)
	if len(ciFiles) == 0 {
		if EnvBool("APP_ARTIFACT_REQUIRE_CI", false) {
			okCheck("ci local report exists", false, ArtifactVerificationCheck{Message: "正式交付前需要跑 scripts/ci-local.sh。"})
		} else {
			warnCheck("ci local report exists", "未找到本地 CI 报告；正式 UAT 前建议运行 scripts/ci-local.sh。")
		}
	} else {
		checkCIReports(ciFiles, add)
	}

	failed := make([]ArtifactVerificationCheck, 0)
	warnings := make([]ArtifactVerificationCheck, 0)
	for _, check := range checks {
		if !check.OK {
			failed = append(failed, check)
		}
		if check.Warning {
			warnings = append(warnings, check)
		}
	}

	kinds := make([]string, 0, len(manifestKinds))
	for kind := range manifestKinds {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)

	return ArtifactVerificationResponse{
		Kind: "image-site-admin-artifact-verification-v1",
		Pass: len(failed) == 0,
		Summary: ArtifactVerificationSummary{
			Manifests:           len(manifestFiles),
			BackupManifests:     backupManifestCount,
			UATBundles:          len(bundleFiles),
			DoctorReports:       len(doctorFiles),
			MigrationReports:    len(migrationFiles),
			RestoreDrillReports: len(restoreDrillFiles),
			SmokeReports:        len(smokeFiles),
			CIReports:           len(ciFiles),
			Warnings:            len(warnings),
			Failures:            len(failed),
		},
		Directories: ArtifactVerificationDirectories{
			OutputDirs: outputDirs,
			BackupDirs: backupDirs,
		},
		ManifestKinds: kinds,
		Checks:        checks,
		Failed:        failed,
		Warnings:      warnings,
		Safeguards: []string{
			"只校验后台当前验收包和服务器归档文件",
			"不连接外部支付或生产模型",
			"不发送短信",
			"不修改业务数据",
		},
		GeneratedAt: time.Now(),
	}
}

func checkArtifactManifest(manifestFile string, backupManifestCount *int, manifestKinds map[string]bool, add func(ArtifactVerificationCheck)) {
	display := displayArtifactPath(manifestFile)
	var manifest localArtifactManifest
	if err := readJSONFile(manifestFile, &manifest); err != nil {
		add(ArtifactVerificationCheck{Name: "manifest readable: " + display, OK: false, Message: err.Error(), File: display})
		return
	}
	target := filepath.Join(filepath.Dir(manifestFile), manifest.File)
	targetDisplay := displayArtifactPath(target)
	if strings.TrimSpace(manifest.File) == "" {
		add(ArtifactVerificationCheck{Name: "manifest target exists: " + display, OK: false, Message: "manifest 缺少 file 字段", File: display})
		return
	}
	info, err := os.Stat(target)
	if err != nil {
		add(ArtifactVerificationCheck{Name: "manifest target exists: " + display, OK: false, Message: "文件不存在", File: targetDisplay})
		return
	}
	add(ArtifactVerificationCheck{Name: "manifest target exists: " + display, OK: true, File: targetDisplay})
	add(ArtifactVerificationCheck{
		Name:         "manifest size matches: " + display,
		OK:           info.Size() == manifest.SizeBytes,
		File:         targetDisplay,
		ExpectedSize: manifest.SizeBytes,
		ActualSize:   info.Size(),
	})
	actualSHA := sha256File(target)
	add(ArtifactVerificationCheck{
		Name:           "manifest sha256 matches: " + display,
		OK:             manifest.SHA256 != "" && manifest.SHA256 == actualSHA,
		File:           targetDisplay,
		ExpectedSHA256: manifest.SHA256,
		ActualSHA256:   actualSHA,
	})
	add(ArtifactVerificationCheck{Name: "manifest kind present: " + display, OK: manifest.Kind != "", File: display, Kind: manifest.Kind})
	if manifest.Kind != "" {
		manifestKinds[manifest.Kind] = true
	}
	switch manifest.Kind {
	case "postgres-dump", "runtime-files", "runtime-snapshot":
		*backupManifestCount = *backupManifestCount + 1
	}
}

func checkUATBundleLike(name string, payload map[string]interface{}, live bool, add func(ArtifactVerificationCheck)) {
	data := mapFromAny(payload["data"])
	if data == nil {
		data = payload
	}
	files := sliceMaps(data["files"])
	kinds := make([]string, 0, len(files))
	for _, item := range files {
		kinds = append(kinds, stringFromAny(item["kind"]))
	}
	requiredKinds := []string{"acceptance-report", "human-report", "launch-readiness", "persistence-health", "external-services", "sandbox-credential-matrix", "sandbox-handoff", "artifact-verification", "delivery-checklist", "operator-handoff", "operator-runbook", "evidence-matrix", "uat-panel"}
	missingKinds := missingStrings(requiredKinds, kinds)
	manifest := mapFromAny(data["manifest"])
	artifactCount := len(files)
	if manifest != nil {
		if count := intFromAny(manifest["artifact_count"]); count > 0 {
			artifactCount = count
		}
	}
	addBundleCheck := func(suffix string, ok bool, check ArtifactVerificationCheck) {
		check.Name = name + suffix
		check.OK = ok
		if !live && !ok && len(files) > 0 {
			check.OK = true
			check.Warning = true
			if check.Message == "" {
				check.Message = "历史验收包使用旧结构；当前实时验收包会作为硬校验。"
			}
		}
		add(check)
	}
	addBundleCheck(" artifact count", artifactCount >= len(requiredKinds), ArtifactVerificationCheck{ArtifactCount: artifactCount})
	addBundleCheck(" required files", len(missingKinds) == 0, ArtifactVerificationCheck{Missing: missingKinds})

	handoff := map[string]interface{}(nil)
	for _, item := range files {
		if stringFromAny(item["kind"]) == "operator-handoff" {
			handoff = mapFromAny(item["content"])
			break
		}
	}
	if handoff == nil {
		if uat := mapFromAny(data["uat"]); uat != nil {
			handoff = mapFromAny(uat["operator_handoff"])
		}
	}
	steps := []map[string]interface{}{}
	if handoff != nil {
		steps = sliceMaps(handoff["steps"])
	}
	stepKeys := make([]string, 0, len(steps))
	for _, step := range steps {
		stepKeys = append(stepKeys, stringFromAny(step["key"]))
	}
	missingSteps := missingStrings([]string{"environment", "sandbox", "workflow", "archive"}, stepKeys)
	addBundleCheck(" operator handoff", handoff != nil && stringFromAny(handoff["next_action"]) != "" && len(missingSteps) == 0, ArtifactVerificationCheck{
		Missing:       missingSteps,
		HandoffStatus: stringFromAny(handoff["status"]),
		NextAction:    stringFromAny(handoff["next_action"]),
	})

	runbook := map[string]interface{}(nil)
	for _, item := range files {
		if stringFromAny(item["kind"]) == "operator-runbook" {
			runbook = mapFromAny(item["content"])
			break
		}
	}
	if runbook == nil {
		if uat := mapFromAny(data["uat"]); uat != nil {
			runbook = mapFromAny(uat["operator_runbook"])
		}
	}
	sections := []map[string]interface{}{}
	if runbook != nil {
		sections = sliceMaps(runbook["sections"])
	}
	sectionKeys := make([]string, 0, len(sections))
	commandCount := 0
	for _, section := range sections {
		sectionKeys = append(sectionKeys, stringFromAny(section["key"]))
		commandCount += len(sliceStringsFromAny(section["commands"]))
	}
	missingSections := missingStrings([]string{"init", "deploy", "sandbox", "backup", "uat"}, sectionKeys)
	addBundleCheck(" operator runbook", runbook != nil && commandCount >= 8 && len(missingSections) == 0, ArtifactVerificationCheck{
		Missing:       missingSections,
		ArtifactCount: commandCount,
		Message:       "验收包包含预生产初始化、部署、沙箱联调、备份恢复和 UAT 命令。",
	})

	evidenceMatrix := []map[string]interface{}(nil)
	for _, item := range files {
		if stringFromAny(item["kind"]) == "evidence-matrix" {
			evidenceMatrix = sliceMaps(item["content"])
			break
		}
	}
	if evidenceMatrix == nil {
		if uat := mapFromAny(data["uat"]); uat != nil {
			evidenceMatrix = sliceMaps(uat["evidence_matrix"])
		}
	}
	evidenceKeys := make([]string, 0, len(evidenceMatrix))
	evidenceCommands := 0
	evidenceFiles := 0
	for _, item := range evidenceMatrix {
		evidenceKeys = append(evidenceKeys, stringFromAny(item["key"]))
		evidenceCommands += len(sliceStringsFromAny(item["commands"]))
		evidenceFiles += len(sliceStringsFromAny(item["evidence_files"]))
	}
	missingEvidence := missingStrings([]string{"preprod_environment", "sandbox_services", "core_workflow", "backup_restore", "uat_handoff"}, evidenceKeys)
	addBundleCheck(" evidence matrix", len(evidenceMatrix) >= 5 && len(missingEvidence) == 0 && evidenceCommands >= 5 && evidenceFiles >= 8, ArtifactVerificationCheck{
		Missing:       missingEvidence,
		ArtifactCount: len(evidenceMatrix),
		Message:       "验收包包含核心链路到页面、命令和证据文件的映射。",
	})

	credentialMatrix := []map[string]interface{}(nil)
	for _, item := range files {
		if stringFromAny(item["kind"]) == "sandbox-credential-matrix" {
			credentialMatrix = sliceMaps(item["content"])
			break
		}
	}
	if credentialMatrix == nil {
		if external := mapFromAny(data["external_services"]); external != nil {
			credentialMatrix = sliceMaps(external["sandbox_credential_matrix"])
		}
	}
	if credentialMatrix == nil {
		if uat := mapFromAny(data["uat"]); uat != nil {
			credentialMatrix = sliceMaps(uat["sandbox_credential_matrix"])
		}
	}
	credentialKeys := make([]string, 0, len(credentialMatrix))
	credentialFields := 0
	sensitiveFields := 0
	serverEnvFields := 0
	adminConfigFields := 0
	for _, item := range credentialMatrix {
		credentialKeys = append(credentialKeys, stringFromAny(item["key"]))
		fields := sliceMaps(item["fields"])
		credentialFields += len(fields)
		for _, field := range fields {
			if boolFromAny(field["sensitive"]) {
				sensitiveFields++
			}
			entry := stringFromAny(field["entry"])
			if strings.Contains(entry, "服务器") {
				serverEnvFields++
			}
			if strings.Contains(entry, "后台") {
				adminConfigFields++
			}
		}
	}
	missingCredentials := missingStrings([]string{"payment", "model", "storage", "smtp", "sms", "error_tracking", "analytics"}, credentialKeys)
	addBundleCheck(" sandbox credential matrix", len(credentialMatrix) >= 7 && len(missingCredentials) == 0 && credentialFields >= 30 && sensitiveFields >= 8 && serverEnvFields >= 6 && adminConfigFields >= 18, ArtifactVerificationCheck{
		Missing:       missingCredentials,
		ArtifactCount: len(credentialMatrix),
		Message:       "验收包包含真实沙箱服务的字段、入口、敏感项和服务器变量清单。",
	})

	credentialHandoff := map[string]interface{}(nil)
	for _, item := range files {
		if stringFromAny(item["kind"]) == "sandbox-handoff" {
			credentialHandoff = mapFromAny(item["content"])
			break
		}
	}
	if credentialHandoff == nil {
		if external := mapFromAny(data["external_services"]); external != nil {
			credentialHandoff = mapFromAny(external["sandbox_credential_handoff"])
		}
	}
	if credentialHandoff == nil {
		if uat := mapFromAny(data["uat"]); uat != nil {
			credentialHandoff = mapFromAny(uat["sandbox_credential_handoff"])
		}
	}
	handoffItems := []map[string]interface{}{}
	operatorChecks := []string{}
	handoffSensitiveFields := 0
	handoffServerEnvFields := 0
	handoffAdminConfigFields := 0
	handoffServices := 0
	handoffStatus := ""
	if credentialHandoff != nil {
		handoffItems = sliceMaps(credentialHandoff["items"])
		operatorChecks = sliceStringsFromAny(credentialHandoff["required_operator_checks"])
		handoffSensitiveFields = intFromAny(credentialHandoff["sensitive_fields"])
		handoffServerEnvFields = intFromAny(credentialHandoff["server_env_fields"])
		handoffAdminConfigFields = intFromAny(credentialHandoff["admin_config_fields"])
		handoffServices = intFromAny(credentialHandoff["services"])
		handoffStatus = stringFromAny(credentialHandoff["status"])
	}
	addBundleCheck(" sandbox handoff", credentialHandoff != nil && len(handoffItems) >= 7 && len(operatorChecks) >= 5 && handoffServices >= 7 && handoffStatus != "" && handoffSensitiveFields >= 8 && handoffServerEnvFields >= 6 && handoffAdminConfigFields >= 18, ArtifactVerificationCheck{
		ArtifactCount: len(handoffItems),
		HandoffStatus: handoffStatus,
		NextAction:    stringFromAny(credentialHandoff["message"]),
		Message:       "验收包包含真实沙箱待提供清单、本地兜底和操作员复核项。",
	})
	if live {
		add(ArtifactVerificationCheck{Name: name + " generated now", OK: true, Message: "后台已基于当前配置和状态生成验收包。"})
	}
}

func checkSmokeReports(smokeFiles []string, add func(ArtifactVerificationCheck)) {
	latest := smokeFiles[len(smokeFiles)-1]
	for _, smokeFile := range lastStringItems(smokeFiles, 3) {
		display := displayArtifactPath(smokeFile)
		payload, err := readJSONMap(smokeFile)
		if err != nil {
			add(ArtifactVerificationCheck{Name: "preprod smoke readable: " + display, OK: false, Message: err.Error(), File: display})
			continue
		}
		handoff := mapFromAny(payload["operator_handoff"])
		nextAction := ""
		status := ""
		if handoff != nil {
			nextAction = stringFromAny(handoff["next_action"])
			status = stringFromAny(handoff["status"])
		}
		if smokeFile == latest {
			add(ArtifactVerificationCheck{Name: "latest preprod smoke pass: " + display, OK: boolFromAny(payload["pass"]), Ready: boolFromAny(payload["acceptance_ready"]), File: display})
			add(ArtifactVerificationCheck{Name: "latest preprod smoke handoff: " + display, OK: nextAction != "", HandoffStatus: status, NextAction: nextAction, File: display})
		} else if nextAction == "" {
			add(ArtifactVerificationCheck{Name: "legacy preprod smoke handoff: " + display, OK: true, Warning: true, Message: "旧 smoke 报告没有交接指南字段，最新报告会作为硬校验。", File: display})
		} else {
			add(ArtifactVerificationCheck{Name: "legacy preprod smoke handoff: " + display, OK: true, HandoffStatus: status, NextAction: nextAction, File: display})
		}
	}
}

func checkMigrationReports(migrationFiles []string, add func(ArtifactVerificationCheck)) {
	latest := migrationFiles[len(migrationFiles)-1]
	for _, migrationFile := range lastStringItems(migrationFiles, 3) {
		display := displayArtifactPath(migrationFile)
		payload, err := readJSONMap(migrationFile)
		if err != nil {
			add(ArtifactVerificationCheck{Name: "preprod migration readable: " + display, OK: false, Message: err.Error(), File: display})
			continue
		}
		pass := boolFromAny(payload["pass"])
		summary := mapFromAny(payload["summary"])
		if migrationFile == latest {
			add(ArtifactVerificationCheck{Name: "latest preprod migration pass: " + display, OK: pass, Ready: pass, File: display})
			add(ArtifactVerificationCheck{Name: "latest preprod migration summary: " + display, OK: summary != nil, File: display})
			mode := stringFromAny(payload["mode"])
			if mode == "static-sql" {
				if EnvBool("APP_ARTIFACT_REQUIRE_LIVE_MIGRATION", false) {
					add(ArtifactVerificationCheck{Name: "latest preprod migration live mode: " + display, OK: false, Message: "正式预生产交付要求连接 Postgres 后运行 migrate-check。", File: display})
				} else {
					add(ArtifactVerificationCheck{Name: "latest preprod migration static mode: " + display, OK: true, Warning: true, Message: "当前是静态 SQL 体检；服务器 UAT 前仍需运行 live migrate-check。", File: display})
				}
			} else {
				add(ArtifactVerificationCheck{Name: "latest preprod migration live mode: " + display, OK: true, Message: firstNonEmptyString(mode, "postgres-live"), File: display})
			}
		} else if !pass {
			add(ArtifactVerificationCheck{Name: "legacy preprod migration pass: " + display, OK: true, Warning: true, Message: "旧迁移报告未通过；最新报告会作为硬校验。", File: display})
		} else {
			add(ArtifactVerificationCheck{Name: "legacy preprod migration pass: " + display, OK: true, Ready: true, File: display})
		}
	}
}

func checkRestoreDrillReports(restoreDrillFiles []string, add func(ArtifactVerificationCheck)) {
	latest := restoreDrillFiles[len(restoreDrillFiles)-1]
	for _, restoreDrillFile := range lastStringItems(restoreDrillFiles, 3) {
		display := displayArtifactPath(restoreDrillFile)
		payload, err := readJSONMap(restoreDrillFile)
		if err != nil {
			add(ArtifactVerificationCheck{Name: "preprod restore drill readable: " + display, OK: false, Message: err.Error(), File: display})
			continue
		}
		pass := boolFromAny(payload["pass"])
		restoreCommand := stringFromAny(payload["restore_command"])
		if restoreDrillFile == latest {
			add(ArtifactVerificationCheck{Name: "latest preprod restore drill pass: " + display, OK: pass, Ready: pass, File: display})
			add(ArtifactVerificationCheck{Name: "latest preprod restore drill command: " + display, OK: restoreCommand != "", NextAction: restoreCommand, File: display})
		} else if !pass {
			add(ArtifactVerificationCheck{Name: "legacy preprod restore drill pass: " + display, OK: true, Warning: true, Message: "旧恢复演练未通过；最新报告会作为硬校验。", File: display})
		} else {
			add(ArtifactVerificationCheck{Name: "legacy preprod restore drill pass: " + display, OK: true, Ready: true, File: display})
		}
	}
}

func checkDoctorReports(doctorFiles []string, add func(ArtifactVerificationCheck)) {
	latest := doctorFiles[len(doctorFiles)-1]
	for _, doctorFile := range lastStringItems(doctorFiles, 3) {
		display := displayArtifactPath(doctorFile)
		payload, err := readJSONMap(doctorFile)
		if err != nil {
			add(ArtifactVerificationCheck{Name: "preprod doctor readable: " + display, OK: false, Message: err.Error(), File: display})
			continue
		}
		pass := boolFromAny(payload["pass"])
		summary := mapFromAny(payload["summary"])
		if doctorFile == latest {
			add(ArtifactVerificationCheck{Name: "latest preprod doctor pass: " + display, OK: pass, Ready: pass, File: display})
			add(ArtifactVerificationCheck{Name: "latest preprod doctor summary: " + display, OK: summary != nil, File: display})
		} else if !pass {
			add(ArtifactVerificationCheck{Name: "legacy preprod doctor pass: " + display, OK: true, Warning: true, Message: "旧体检报告未通过；最新报告会作为硬校验。", File: display})
		} else {
			add(ArtifactVerificationCheck{Name: "legacy preprod doctor pass: " + display, OK: true, Ready: true, File: display})
		}
	}
}

func checkCIReports(ciFiles []string, add func(ArtifactVerificationCheck)) {
	latest := ciFiles[len(ciFiles)-1]
	for _, ciFile := range lastStringItems(ciFiles, 3) {
		display := displayArtifactPath(ciFile)
		payload, err := readJSONMap(ciFile)
		if err != nil {
			add(ArtifactVerificationCheck{Name: "ci local report readable: " + display, OK: false, Message: err.Error(), File: display})
			continue
		}
		pass := boolFromAny(payload["pass"])
		summary := mapFromAny(payload["summary"])
		steps := sliceMaps(payload["steps"])
		if ciFile == latest {
			add(ArtifactVerificationCheck{Name: "latest ci local pass: " + display, OK: pass, Ready: pass, File: display})
			add(ArtifactVerificationCheck{Name: "latest ci local summary: " + display, OK: summary != nil && intFromAny(summary["steps"]) > 0, File: display, ArtifactCount: intFromAny(summary["steps"])})
			add(ArtifactVerificationCheck{Name: "latest ci local steps: " + display, OK: len(steps) > 0, File: display, ArtifactCount: len(steps)})
		} else if !pass {
			add(ArtifactVerificationCheck{Name: "legacy ci local pass: " + display, OK: true, Warning: true, Message: "旧 CI 报告未通过；最新报告会作为硬校验。", File: display})
		} else {
			add(ArtifactVerificationCheck{Name: "legacy ci local pass: " + display, OK: true, Ready: true, File: display})
		}
	}
}

func writeLocalArtifactManifest(file string, kind string) error {
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	manifest := localArtifactManifest{
		Kind:      kind,
		Project:   "image-site",
		EnvFile:   os.Getenv("ENV_FILE"),
		File:      filepath.Base(file),
		SizeBytes: info.Size(),
		SHA256:    sha256File(file),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	bytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file+".manifest.json", append(bytes, '\n'), 0o644)
}

func bundleToMap(bundle UATAcceptanceBundle) map[string]interface{} {
	bytes, _ := json.Marshal(bundle)
	var payload map[string]interface{}
	_ = json.Unmarshal(bytes, &payload)
	return payload
}

func collectArtifactFiles(dirs []string) []string {
	seen := map[string]bool{}
	files := make([]string, 0)
	for _, dir := range dirs {
		if strings.TrimSpace(dir) == "" {
			continue
		}
		_ = filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry == nil || entry.IsDir() {
				return nil
			}
			absolute, _ := filepath.Abs(path)
			if !seen[absolute] {
				seen[absolute] = true
				files = append(files, path)
			}
			return nil
		})
	}
	sort.Strings(files)
	return files
}

func filterArtifactFiles(files []string, match func(string) bool) []string {
	result := make([]string, 0)
	for _, file := range files {
		if match(file) {
			result = append(result, file)
		}
	}
	return result
}

func readJSONMap(file string) (map[string]interface{}, error) {
	var payload map[string]interface{}
	err := readJSONFile(file, &payload)
	return payload, err
}

func readJSONFile(file string, target interface{}) error {
	bytes, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(bytes, target)
}

func sha256File(file string) string {
	bytes, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(bytes)
	return fmt.Sprintf("%x", sum)
}

func displayArtifactPath(path string) string {
	if rel, err := filepath.Rel(".", path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return path
}

func mapFromAny(value interface{}) map[string]interface{} {
	item, _ := value.(map[string]interface{})
	return item
}

func sliceMaps(value interface{}) []map[string]interface{} {
	raw, ok := value.([]interface{})
	if !ok {
		return nil
	}
	result := make([]map[string]interface{}, 0, len(raw))
	for _, item := range raw {
		if mapped := mapFromAny(item); mapped != nil {
			result = append(result, mapped)
		}
	}
	return result
}

func stringFromAny(value interface{}) string {
	switch typed := value.(type) {
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return ""
	}
}

func sliceStringsFromAny(value interface{}) []string {
	raw, ok := value.([]interface{})
	if !ok {
		return nil
	}
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		if text := stringFromAny(item); text != "" {
			result = append(result, text)
		}
	}
	return result
}

func boolFromAny(value interface{}) bool {
	typed, _ := value.(bool)
	return typed
}

func intFromAny(value interface{}) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	default:
		return 0
	}
}

func firstNonEmptyString(items ...string) string {
	for _, item := range items {
		if strings.TrimSpace(item) != "" {
			return item
		}
	}
	return ""
}

func missingStrings(required []string, actual []string) []string {
	set := make(map[string]bool, len(actual))
	for _, item := range actual {
		if item != "" {
			set[item] = true
		}
	}
	missing := make([]string, 0)
	for _, item := range required {
		if !set[item] {
			missing = append(missing, item)
		}
	}
	return missing
}

func uniqueNonEmptyStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		value := strings.TrimSpace(item)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func lastStringItems(items []string, limit int) []string {
	if limit <= 0 || len(items) <= limit {
		return items
	}
	return items[len(items)-limit:]
}
