resource "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy" "example" {
  name                    = "terraform-teams-messaging-policy"
  description             = "Controls chat content for managed users"
  allow_giphy             = false
  allow_user_edit_message = true
}
