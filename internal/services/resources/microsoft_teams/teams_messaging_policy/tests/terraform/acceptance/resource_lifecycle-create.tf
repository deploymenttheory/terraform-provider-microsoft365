resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy" "test" {
  name                    = "acc-test-teams-messaging-policy-${random_string.suffix.result}"
  description             = "Initial SDK messaging policy"
  allow_giphy             = false
  allow_user_edit_message = false
}
