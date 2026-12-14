resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy" "test" {
  name                              = "acc-test-teams-shifts-policy-${random_string.suffix.result}"
  shift_notice_frequency            = "Always"
  shift_notice_message_type         = "CustomMessage"
  shift_notice_message_custom       = "Your next shift will begin shortly."
  access_type                       = "UnrestrictedAccess_TeamsApp"
  access_grace_period_minutes       = 10
  enable_schedule_owner_permissions = true

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
