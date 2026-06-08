package app

import "strings"

// userVisibleTaskMetadataKeys 是允许返回给「普通用户」的任务 metadata 字段白名单。
// 默认拒绝其余字段，防止把上游/内部细节（model_mode、execution_mode、storage_* 等）泄露给前端。
var userVisibleTaskMetadataKeys = map[string]bool{
	"result_assets":    true,
	"result_text":      true,
	"result_html":      true,
	"output_asset_url": true,
	"input_asset_url":  true,
	"compare":          true,
	"estimated_cost":   true,
	"cost":             true,
	"scene_code":       true,
	"aspect_ratio":     true,
	"generate_count":   true,
	"workflow_status":  true,
	"failure_reason":   true,
	"finished_at":      true,
	"duration_ms":      true,
	"retry_count":      true,
	"billing_status":   true,
	"web_draft":        true,
	"progress":         true,
}

// sanitizeTaskForUser 返回任务的脱敏副本，用于所有面向「普通用户」的响应：
//   - 抹掉上游网关地址(Endpoint)、后端类型(BackendType)、后端ID(BackendID)，
//     避免任意登录用户拿到真实模型网关地址（可被直连/滥用）或识破中转来源；
//   - BackendName 保留：由后台设置为平台品牌展示名（后台须保证不填真实模型名）；
//   - Metadata 仅白名单放行展示字段，剔除 model_mode/execution_mode/storage_* 等内部字段。
//
// 注意：管理员接口（/api/admin/*）不得调用本函数——管理员需要完整信息排障。
func sanitizeTaskForUser(task TaskRecord) TaskRecord {
	task.Endpoint = ""
	task.BackendType = ""
	task.BackendID = ""
	// BackendName 默认即模型代号（如 gpt-image-1），同样不得泄露给前端；清空后前端回退通用「商业视觉模型」。
	task.BackendName = ""
	task.Metadata = sanitizeMetadataForUser(task.Metadata)
	return task
}

// sanitizeMetadataForUser 按白名单过滤任务 metadata，剔除内部/上游字段，返回新 map（不修改入参）。
func sanitizeMetadataForUser(md map[string]interface{}) map[string]interface{} {
	if md == nil {
		return nil
	}
	clean := make(map[string]interface{}, len(md))
	for key, value := range md {
		if userVisibleTaskMetadataKeys[key] {
			clean[key] = value
		}
	}
	return clean
}

// sanitizeTasksForUser 批量脱敏。
func sanitizeTasksForUser(tasks []TaskRecord) []TaskRecord {
	out := make([]TaskRecord, len(tasks))
	for i, task := range tasks {
		out[i] = sanitizeTaskForUser(task)
	}
	return out
}

// sanitizeTaskPtrForUser 返回脱敏副本的指针（用于响应结构里 *TaskRecord 字段）。
func sanitizeTaskPtrForUser(task TaskRecord) *TaskRecord {
	sanitized := sanitizeTaskForUser(task)
	return &sanitized
}

// cleanAssetName 从 metadata["clean_assets"] 取第 index（0-based）个干净原图文件名。
// 兼容内存态 []string 与 Postgres JSON 回读的 []interface{}。
func cleanAssetName(md map[string]interface{}, index int) string {
	if md == nil || index < 0 {
		return ""
	}
	switch arr := md["clean_assets"].(type) {
	case []string:
		if index < len(arr) {
			return arr[index]
		}
	case []interface{}:
		if index < len(arr) {
			if s, ok := arr[index].(string); ok {
				return s
			}
		}
	}
	return ""
}

// isSafeAssetName 仅允许无路径分隔/无 .. 的纯文件名，防止下载端点的路径穿越。
func isSafeAssetName(name string) bool {
	if name == "" || len(name) > 256 {
		return false
	}
	if strings.ContainsAny(name, "/\\") || strings.Contains(name, "..") {
		return false
	}
	return true
}
