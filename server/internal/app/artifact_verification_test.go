package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildArtifactVerificationChecksLiveBundleAndBackupManifest(t *testing.T) {
	root := t.TempDir()
	outputDir := filepath.Join(root, "output")
	backupDir := filepath.Join(root, "backups")
	t.Setenv("APP_ARTIFACT_DIR", outputDir)
	t.Setenv("APP_ARTIFACT_BACKUP_DIR", backupDir)
	t.Setenv("APP_BACKUP_DIR", backupDir)
	t.Setenv("APP_ARTIFACT_REQUIRE_BACKUP", "true")
	t.Setenv("APP_ARTIFACT_REQUIRE_SMOKE", "false")

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatal(err)
	}

	config := defaultPublicSiteConfigFromEnv()
	state := defaultRuntimeState()
	backup, err := CreateLocalBackup(config, state, "json-file")
	if err != nil {
		t.Fatalf("expected backup creation to succeed: %v", err)
	}
	if backup.FileName == "" {
		t.Fatal("expected backup file name")
	}
	if _, err := os.Stat(filepath.Join(backupDir, backup.FileName+".manifest.json")); err != nil {
		t.Fatalf("expected backup manifest to exist: %v", err)
	}
	writeTestMigrationReport(t, outputDir)
	writeTestDoctorReport(t, outputDir)
	writeTestRestoreDrillReport(t, outputDir)
	writeTestCIReport(t, outputDir)

	bundle := BuildUATAcceptanceBundle(config, ConfigLifecycleStatus{Version: 1}, state, nil, NewRuntimeStateStore())
	report := BuildArtifactVerification(&bundle)
	if !report.Pass {
		t.Fatalf("expected artifact verification to pass, failed=%+v", report.Failed)
	}
	if report.Summary.BackupManifests < 1 {
		t.Fatalf("expected backup manifest to be counted, got %+v", report.Summary)
	}
	if report.Summary.MigrationReports < 1 {
		t.Fatalf("expected migration report to be counted, got %+v", report.Summary)
	}
	if report.Summary.DoctorReports < 1 {
		t.Fatalf("expected doctor report to be counted, got %+v", report.Summary)
	}
	if report.Summary.RestoreDrillReports < 1 {
		t.Fatalf("expected restore drill report to be counted, got %+v", report.Summary)
	}
	if report.Summary.CIReports < 1 {
		t.Fatalf("expected CI report to be counted, got %+v", report.Summary)
	}
	if !hasArtifactCheck(report.Checks, "current uat bundle operator handoff") {
		t.Fatalf("expected live bundle handoff check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "current uat bundle operator runbook") {
		t.Fatalf("expected live bundle runbook check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "current uat bundle evidence matrix") {
		t.Fatalf("expected live bundle evidence matrix check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "current uat bundle sandbox credential matrix") {
		t.Fatalf("expected live bundle sandbox credential matrix check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "current uat bundle sandbox handoff") {
		t.Fatalf("expected live bundle sandbox handoff check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "latest preprod migration pass") {
		t.Fatalf("expected latest migration check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "latest preprod migration live mode") {
		t.Fatalf("expected latest migration mode check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "latest preprod doctor pass") {
		t.Fatalf("expected latest doctor check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "latest preprod restore drill pass") {
		t.Fatalf("expected latest restore drill check, checks=%+v", report.Checks)
	}
	if !hasArtifactCheck(report.Checks, "latest ci local pass") {
		t.Fatalf("expected latest CI check, checks=%+v", report.Checks)
	}
}

func TestBuildArtifactVerificationFailsTamperedManifest(t *testing.T) {
	root := t.TempDir()
	backupDir := filepath.Join(root, "backups")
	t.Setenv("APP_ARTIFACT_DIR", filepath.Join(root, "output"))
	t.Setenv("APP_ARTIFACT_BACKUP_DIR", backupDir)
	t.Setenv("APP_BACKUP_DIR", backupDir)
	t.Setenv("APP_ARTIFACT_REQUIRE_BACKUP", "true")

	config := defaultPublicSiteConfigFromEnv()
	state := defaultRuntimeState()
	backup, err := CreateLocalBackup(config, state, "json-file")
	if err != nil {
		t.Fatalf("expected backup creation to succeed: %v", err)
	}
	manifestPath := filepath.Join(backupDir, backup.FileName+".manifest.json")
	if err := os.WriteFile(manifestPath, []byte(`{"kind":"runtime-snapshot","file":"`+backup.FileName+`","size_bytes":1,"sha256":"bad"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	report := BuildArtifactVerification(nil)
	if report.Pass {
		t.Fatalf("expected tampered manifest to fail")
	}
	if !hasArtifactCheck(report.Failed, "manifest sha256 matches") {
		t.Fatalf("expected checksum failure, failed=%+v", report.Failed)
	}
}

func hasArtifactCheck(checks []ArtifactVerificationCheck, text string) bool {
	for _, check := range checks {
		if strings.Contains(check.Name, text) {
			return true
		}
	}
	return false
}

func writeTestMigrationReport(t *testing.T, outputDir string) {
	t.Helper()
	file := filepath.Join(outputDir, "preprod-migration-check-test.json")
	if err := os.WriteFile(file, []byte(`{"kind":"image-site-preprod-migration-check-v1","mode":"postgres-live","pass":true,"summary":{"missing_tables":0,"missing_indexes":0,"missing_constraints":0,"missing_columns":0}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeLocalArtifactManifest(file, "preprod-migration-check"); err != nil {
		t.Fatal(err)
	}
}

func writeTestDoctorReport(t *testing.T, outputDir string) {
	t.Helper()
	file := filepath.Join(outputDir, "preprod-doctor-report-test.json")
	if err := os.WriteFile(file, []byte(`{"kind":"image-site-preprod-doctor-report-v1","pass":true,"summary":{"ok":42,"warnings":0,"failures":0}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeLocalArtifactManifest(file, "preprod-doctor-report"); err != nil {
		t.Fatal(err)
	}
}

func writeTestRestoreDrillReport(t *testing.T, outputDir string) {
	t.Helper()
	file := filepath.Join(outputDir, "preprod-restore-drill-test.json")
	payload := `{"kind":"image-site-preprod-restore-drill-v1","pass":true,"restore_command":"RESTORE_CONFIRM=YES ENV_FILE=.env.preprod bash deploy/preprod.sh restore-db backups/postgres-test.sql.gz","checks":[{"name":"database dump gzip readable","ok":true}]}`
	if err := os.WriteFile(file, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeLocalArtifactManifest(file, "preprod-restore-drill"); err != nil {
		t.Fatal(err)
	}
}

func writeTestCIReport(t *testing.T, outputDir string) {
	t.Helper()
	file := filepath.Join(outputDir, "ci-local-report-test.json")
	payload := `{"kind":"image-site-ci-local-report-v1","pass":true,"summary":{"steps":7,"passed":7,"failed":0,"skipped":0},"steps":[{"name":"frontend production build","status":0,"ok":true,"skipped":false}]}`
	if err := os.WriteFile(file, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := writeLocalArtifactManifest(file, "ci-local-report"); err != nil {
		t.Fatal(err)
	}
}
