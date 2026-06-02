package app

import "testing"

func TestStorageTestMatchesCurrentConfig(t *testing.T) {
	localStorage := defaultStorageSettingsConfig()
	localStorage.ObjectStorageEnabled = false

	localRecord := ExternalServiceTestRecord{
		Service: "storage",
		Status:  "ready",
		Metadata: map[string]interface{}{
			"write_test":     true,
			"object_enabled": false,
			"provider":       "local",
		},
	}
	if !latestStorageTestReadyForConfig([]ExternalServiceTestRecord{localRecord}, localStorage) {
		t.Fatal("expected local storage check to match local config")
	}

	objectStorage := localStorage
	objectStorage.ObjectStorageEnabled = true
	objectStorage.ObjectStorageProvider = "minio"
	objectStorage.Endpoint = "http://minio:9000"
	objectStorage.Bucket = "image-site-sandbox"
	objectStorage.AccessKey = "sandbox-access"
	objectStorage.SecretKey = "sandbox-secret"
	if latestStorageTestReadyForConfig([]ExternalServiceTestRecord{localRecord}, objectStorage) {
		t.Fatal("expected old local storage check not to satisfy object storage config")
	}

	objectRecord := ExternalServiceTestRecord{
		Service: "storage",
		Status:  "ready",
		Metadata: map[string]interface{}{
			"write_test":     true,
			"object_enabled": true,
			"provider":       "minio",
			"deleted":        true,
		},
	}
	if !latestStorageTestReadyForConfig([]ExternalServiceTestRecord{objectRecord}, objectStorage) {
		t.Fatal("expected object storage write/delete evidence to match object storage config")
	}

	objectRecord.Metadata["deleted"] = false
	if latestStorageTestReadyForConfig([]ExternalServiceTestRecord{objectRecord}, objectStorage) {
		t.Fatal("expected object storage check without delete evidence to fail readiness")
	}
}
