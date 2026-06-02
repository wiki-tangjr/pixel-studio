package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUATAcceptanceIncludesArtifactVerification(t *testing.T) {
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
	if _, err := CreateLocalBackup(config, state, "json-file"); err != nil {
		t.Fatalf("expected backup creation to succeed: %v", err)
	}
	writeTestMigrationReport(t, outputDir)
	writeTestDoctorReport(t, outputDir)
	writeTestRestoreDrillReport(t, outputDir)

	report := BuildUATAcceptanceReport(config, ConfigLifecycleStatus{Version: 1}, state, nil, NewRuntimeStateStore())
	if report.ArtifactVerification.Kind == "" {
		t.Fatal("expected acceptance report to include artifact verification")
	}
	if report.UAT.ArtifactVerification.Kind == "" {
		t.Fatal("expected UAT panel to include artifact verification")
	}
	if !hasDeliveryItem(report.UAT.DeliveryChecklist, "artifact_verification") {
		t.Fatalf("expected delivery checklist to include artifact verification, got %+v", report.UAT.DeliveryChecklist)
	}
	if report.ArtifactVerification.Summary.MigrationReports < 1 {
		t.Fatalf("expected acceptance report to include migration artifact evidence, got %+v", report.ArtifactVerification.Summary)
	}
	if report.ArtifactVerification.Summary.DoctorReports < 1 {
		t.Fatalf("expected acceptance report to include doctor artifact evidence, got %+v", report.ArtifactVerification.Summary)
	}
	if report.ArtifactVerification.Summary.RestoreDrillReports < 1 {
		t.Fatalf("expected acceptance report to include restore drill artifact evidence, got %+v", report.ArtifactVerification.Summary)
	}

	bundle := BuildUATAcceptanceBundle(config, ConfigLifecycleStatus{Version: 1}, state, nil, NewRuntimeStateStore())
	if bundle.Manifest.ArtifactCount < 13 {
		t.Fatalf("expected at least 13 bundle files, got %+v", bundle.Manifest)
	}
	if !hasBundleKind(bundle.Files, "artifact-verification") {
		t.Fatalf("expected artifact-verification bundle file, got %+v", bundle.Files)
	}
	if !hasBundleKind(bundle.Files, "operator-runbook") {
		t.Fatalf("expected operator-runbook bundle file, got %+v", bundle.Files)
	}
	if !hasBundleKind(bundle.Files, "evidence-matrix") {
		t.Fatalf("expected evidence-matrix bundle file, got %+v", bundle.Files)
	}
	if !hasBundleKind(bundle.Files, "sandbox-credential-matrix") {
		t.Fatalf("expected sandbox-credential-matrix bundle file, got %+v", bundle.Files)
	}
	if !hasBundleKind(bundle.Files, "sandbox-handoff") {
		t.Fatalf("expected sandbox-handoff bundle file, got %+v", bundle.Files)
	}
	runbook := findBundleFileContent[UATOperatorRunbook](bundle.Files, "operator-runbook")
	if runbook.Version == "" || len(runbook.Sections) < 5 {
		t.Fatalf("expected operator runbook with handoff commands, got %+v", runbook)
	}
	matrix := findBundleFileContent[[]UATEvidenceMatrixItem](bundle.Files, "evidence-matrix")
	if len(matrix) < 5 || !hasEvidenceMatrixItem(matrix, "core_workflow") || !hasEvidenceMatrixItem(matrix, "backup_restore") {
		t.Fatalf("expected evidence matrix to cover core workflow and backup, got %+v", matrix)
	}
	credentials := findBundleFileContent[[]SandboxCredentialMatrixItem](bundle.Files, "sandbox-credential-matrix")
	if len(credentials) < 7 || !hasCredentialMatrixItem(credentials, "payment") || !hasCredentialMatrixItem(credentials, "storage") {
		t.Fatalf("expected sandbox credential matrix to cover payment and storage, got %+v", credentials)
	}
	handoff := findBundleFileContent[SandboxCredentialHandoff](bundle.Files, "sandbox-handoff")
	if len(handoff.Items) < 7 || len(handoff.RequiredOperatorChecks) < 5 || handoff.Services < 7 {
		t.Fatalf("expected sandbox handoff to cover service checklist and operator checks, got %+v", handoff)
	}
}

func hasDeliveryItem(items []UATDeliveryChecklistItem, key string) bool {
	for _, item := range items {
		if item.Key == key {
			return true
		}
	}
	return false
}

func hasBundleKind(files []UATAcceptanceBundleFile, kind string) bool {
	for _, file := range files {
		if file.Kind == kind {
			return true
		}
	}
	return false
}

func hasEvidenceMatrixItem(items []UATEvidenceMatrixItem, key string) bool {
	for _, item := range items {
		if item.Key == key {
			return true
		}
	}
	return false
}

func hasCredentialMatrixItem(items []SandboxCredentialMatrixItem, key string) bool {
	for _, item := range items {
		if item.Key == key {
			return true
		}
	}
	return false
}

func findBundleFileContent[T any](files []UATAcceptanceBundleFile, kind string) T {
	var zero T
	for _, file := range files {
		if file.Kind != kind {
			continue
		}
		value, _ := file.Content.(T)
		return value
	}
	return zero
}
