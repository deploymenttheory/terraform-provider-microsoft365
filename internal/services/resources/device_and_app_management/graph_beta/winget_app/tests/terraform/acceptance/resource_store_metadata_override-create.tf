resource "random_string" "suffix" {
  length  = 8
  special = false
  upper   = false
}

resource "microsoft365_graph_beta_device_and_app_management_win_get_app" "store_metadata_override" {
  package_identifier              = "9NZVDKPMR9RD"
  automatically_generate_metadata = true
  display_name                    = "acc-test-winget-auto-metadata-override-${random_string.suffix.result}"
  notes                           = "acc-test-winget-auto-metadata-override-${random_string.suffix.result}"
  role_scope_tag_ids              = ["0"]

  install_experience = {
    run_as_account = "system"
  }
}
