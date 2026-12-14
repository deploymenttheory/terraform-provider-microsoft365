resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_media_connectivity_policy" "test" {
  name              = "acc-test-teams-media-connectivity-policy-${random_string.suffix.result}"
  direct_connection = "Disabled"

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
