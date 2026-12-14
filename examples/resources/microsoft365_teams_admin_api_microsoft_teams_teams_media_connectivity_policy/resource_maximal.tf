resource "microsoft365_teams_admin_api_microsoft_teams_teams_media_connectivity_policy" "example" {
  name              = "terraform-teams-media-connectivity-policy"
  direct_connection = "Disabled"

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
