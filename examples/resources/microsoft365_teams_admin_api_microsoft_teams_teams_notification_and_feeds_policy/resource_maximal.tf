resource "microsoft365_teams_admin_api_microsoft_teams_teams_notification_and_feeds_policy" "example" {
  name                         = "terraform-teams-notification-and-feeds-policy"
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
