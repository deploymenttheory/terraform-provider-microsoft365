resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_work_load_policy" "test" {
  name                   = "acc-test-teams-work-load-policy-${random_string.suffix.result}"
  description            = "Terraform workload policy"
  allow_calling          = false
  allow_calling_pinned   = false
  allow_meeting          = false
  allow_meeting_pinned   = false
  allow_messaging        = false
  allow_messaging_pinned = false

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
