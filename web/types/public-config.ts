export interface AiStrategyRule {
  visible_label_enabled: boolean
  metadata_label_enabled: boolean
  download_clean_allowed: boolean
}

export interface AiStrategyConfig {
  enabled: boolean
  guest_rule: AiStrategyRule
  free_user_rule: AiStrategyRule
  paid_user_rule: AiStrategyRule
}

export interface PublicConfigResponse {
  code: number
  message: string
  data: {
    app_name: string
    tagline: string
    default_locale: string
    feature_guest_trial: boolean
    feature_ai_label: boolean
    ai_label_strategy: AiStrategyConfig
  }
  request_id: string
}
