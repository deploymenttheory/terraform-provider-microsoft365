resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_work_load_policy" "test" {
  name = "acc-test-teams-work-load-policy-${random_string.suffix.result}"
}
