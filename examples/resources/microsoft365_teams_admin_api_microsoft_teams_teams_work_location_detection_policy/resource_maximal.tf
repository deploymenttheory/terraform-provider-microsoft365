resource "microsoft365_teams_admin_api_microsoft_teams_teams_work_location_detection_policy" "example" {
  name                           = "terraform-teams-work-location-detection-policy"
  enable_work_location_detection = true
  user_settings_default          = "Enabled"

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
