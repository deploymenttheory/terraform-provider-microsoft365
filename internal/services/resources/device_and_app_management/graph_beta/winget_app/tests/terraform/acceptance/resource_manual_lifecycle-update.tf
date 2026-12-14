resource "random_string" "suffix" {
  length  = 8
  special = false
  upper   = false
}

resource "microsoft365_graph_beta_device_and_app_management_win_get_app" "manual_lifecycle" {
  package_identifier              = "9NZVDKPMR9RD"
  automatically_generate_metadata = false
  display_name                    = "acc-test-winget-manual-${random_string.suffix.result}"
  description                     = "WinGet acceptance fixture"
  publisher                       = "Mozilla"
  developer                       = "Fixture developer"
  owner                           = "Fixture owner"
  notes                           = "Updated WinGet notes"
  information_url                 = "https://www.mozilla.org/firefox/"
  privacy_information_url         = "https://www.mozilla.org/privacy/firefox/"
  is_featured                     = true
  role_scope_tag_ids              = ["0"]

  install_experience = {
    run_as_account = "system"
  }
}
