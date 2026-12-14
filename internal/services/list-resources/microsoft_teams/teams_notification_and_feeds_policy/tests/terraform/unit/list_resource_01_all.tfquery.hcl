provider "microsoft365" {}

list "microsoft365_teams_admin_api_microsoft_teams_teams_notification_and_feeds_policy" "all" {
  provider         = microsoft365
  include_resource = true
  config {}
}
