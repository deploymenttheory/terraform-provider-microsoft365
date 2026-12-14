resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy" "test" {
  name                              = "acc-test-teams-shifts-policy-${random_string.suffix.result}"
  shift_notice_frequency            = "Always"
  access_grace_period_minutes       = 10
  enable_schedule_owner_permissions = false
}
