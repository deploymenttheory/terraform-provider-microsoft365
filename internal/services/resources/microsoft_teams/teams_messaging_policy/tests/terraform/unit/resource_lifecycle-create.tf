resource "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy" "test" {
  name                    = "fixture-policy"
  description             = "Initial SDK messaging policy"
  allow_giphy             = false
  allow_user_edit_message = false

  timeouts = {
    read = "30s"
  }
}
