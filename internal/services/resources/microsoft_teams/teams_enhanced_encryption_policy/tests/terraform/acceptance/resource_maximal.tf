resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_enhanced_encryption_policy" "test" {
  name                                       = "acc-test-teams-enhanced-encryption-policy-${random_string.suffix.result}"
  description                                = "Terraform enhanced encryption policy"
  calling_end_to_end_encryption_enabled_type = "Disabled"
  meeting_end_to_end_encryption              = "DisabledUserOverride"

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
