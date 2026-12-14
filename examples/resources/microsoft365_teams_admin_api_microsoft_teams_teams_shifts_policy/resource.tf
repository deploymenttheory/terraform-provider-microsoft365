resource "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy" "example" {
  name                              = "terraform-teams-shifts-policy"
  shift_notice_frequency            = "Always"
  access_grace_period_minutes       = 5
  enable_schedule_owner_permissions = true
}
