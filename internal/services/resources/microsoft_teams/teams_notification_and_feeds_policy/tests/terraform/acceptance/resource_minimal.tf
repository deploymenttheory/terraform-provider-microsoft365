resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_notification_and_feeds_policy" "test" {
  name = "acc-test-teams-notification-and-feeds-policy-${random_string.suffix.result}"
}
