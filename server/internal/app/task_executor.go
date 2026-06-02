package app

import "time"

func CompleteTaskForLocalPreview(task TaskRecord) TaskRecord {
	if task.Metadata == nil {
		task.Metadata = map[string]interface{}{}
	}

	inputAsset, _ := task.Metadata["input_asset_url"].(string)
	outputAsset, _ := task.Metadata["output_asset_url"].(string)
	if inputAsset == "" {
		inputAsset = DefaultPreviewInputAsset(task.TaskType)
		task.Metadata["input_asset_url"] = inputAsset
	}
	if outputAsset == "" {
		outputAsset = DefaultPreviewOutputAsset(task.TaskType)
		task.Metadata["output_asset_url"] = outputAsset
	}

	task.Status = "succeeded"
	task.Metadata["execution_mode"] = "local-preview"
	task.Metadata["started_at"] = task.CreatedAt
	task.Metadata["finished_at"] = time.Now()
	task.Metadata["duration_ms"] = 820
	task.Metadata["result_assets"] = []map[string]interface{}{
		{
			"url":        outputAsset,
			"type":       "image",
			"resolution": task.Resolution,
			"index":      1,
		},
	}
	if task.GenerateNum > 1 && task.TaskType != "video_generate" {
		task.Metadata["result_assets"] = BuildPreviewResultAssets(task.GenerateNum, task.Resolution, outputAsset)
	}
	task.Metadata["compare"] = map[string]interface{}{
		"enabled":    task.TaskType != "image_generate",
		"before_url": inputAsset,
		"after_url":  outputAsset,
	}
	return task
}

func DefaultPreviewInputAsset(taskType string) string {
	switch taskType {
	case "image_to_image", "image_upscale", "image_edit", "inpaint", "background_replace":
		return "/generated-showcases/china-ecommerce-taobao-fashion-hero.png"
	default:
		return ""
	}
}

func DefaultPreviewOutputAsset(taskType string) string {
	switch taskType {
	case "image_to_image":
		return "/generated-showcases/china-brand-ip-character-hero.png"
	case "image_edit", "inpaint":
		return "/generated-showcases/china-studio-wedding-hero.png"
	case "image_upscale":
		return "/generated-showcases/china-brand-skincare-kv-hero.png"
	case "background_replace":
		return "/generated-showcases/china-interior-living-room-hero.png"
	case "video_generate":
		return "/generated-ui/workspace-atmosphere.png"
	case "web_generate":
		return "/generated-ui/workspace-atmosphere.png"
	default:
		return "/generated-showcases/china-interior-living-room-hero.png"
	}
}

func BuildPreviewResultAssets(count int, resolution string, fallbackURL string) []map[string]interface{} {
	if count <= 0 {
		count = 1
	}
	urls := []string{
		fallbackURL,
		"/generated-showcases/china-studio-wedding-hero.png",
		"/generated-showcases/china-ecommerce-product-hero.png",
		"/generated-showcases/china-brand-skincare-kv-hero.png",
	}
	result := make([]map[string]interface{}, 0, count)
	for i := 0; i < count; i++ {
		url := urls[i%len(urls)]
		if url == "" {
			url = fallbackURL
		}
		result = append(result, map[string]interface{}{
			"url":        url,
			"type":       "image",
			"resolution": resolution,
			"index":      i + 1,
		})
	}
	return result
}
