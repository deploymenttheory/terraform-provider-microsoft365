resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_feedback_policy" "test" {
  name                        = "acc-test-teams-feedback-policy-${random_string.suffix.result}"
  user_initiated_mode         = "Disabled"
  receive_surveys_mode        = "Disabled"
  allow_screenshot_collection = false
  allow_email_collection      = false
  allow_log_collection        = false
  enable_feature_suggestions  = false

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
