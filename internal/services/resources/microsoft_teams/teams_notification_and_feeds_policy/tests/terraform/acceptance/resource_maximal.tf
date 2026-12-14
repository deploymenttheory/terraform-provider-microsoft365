resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_notification_and_feeds_policy" "test" {
  name                         = "acc-test-teams-notification-and-feeds-policy-${random_string.suffix.result}"
  description                  = "Terraform notification and feeds policy"
  suggested_feeds_enabled_type = "EnabledUserOverride"
  trending_feeds_enabled_type  = "EnabledUserOverride"

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
