resource "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy" "test" {
  name                              = "fixture-policy"
  shift_notice_frequency            = "Always"
  access_grace_period_minutes       = 10
  enable_schedule_owner_permissions = false

  timeouts = {
    read = "45s"
  }
}
