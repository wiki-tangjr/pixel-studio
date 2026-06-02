package app

import "errors"

func PickBackend(config ModelRoutingConfig, capability string) (ModelBackendConfig, error) {
	candidates := make([]ModelBackendConfig, 0)
	for _, backend := range config.Backends {
		if backend.Enabled && backend.Capability == capability {
			candidates = append(candidates, backend)
		}
	}

	if len(candidates) == 0 {
		return ModelBackendConfig{}, errors.New("no enabled backend for capability: " + capability)
	}

	selected := candidates[0]
	for _, backend := range candidates[1:] {
		if backend.Weight > selected.Weight {
			selected = backend
		}
	}

	return selected, nil
}

func PreviewBackendSelection(config ModelRoutingConfig) map[string]interface{} {
	result := map[string]interface{}{
		"strategy": config.Strategy,
	}

	capabilities := []string{"image_generate", "image_edit", "image_upscale", "inpaint", "video_generate", "text_assist"}
	for _, capability := range capabilities {
		selected, err := PickBackend(config, capability)
		if err != nil {
			result[capability] = map[string]interface{}{
				"error": err.Error(),
			}
			continue
		}

		result[capability] = map[string]interface{}{
			"backend_id":   selected.ID,
			"backend_name": selected.Name,
			"base_url":     selected.BaseURL,
			"weight":       selected.Weight,
		}
	}

	return result
}
