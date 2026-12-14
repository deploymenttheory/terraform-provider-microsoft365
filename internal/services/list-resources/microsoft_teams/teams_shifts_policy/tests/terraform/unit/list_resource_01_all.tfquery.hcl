provider "microsoft365" {}

list "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy" "all" {
  provider         = microsoft365
  include_resource = true
  config {}
}
