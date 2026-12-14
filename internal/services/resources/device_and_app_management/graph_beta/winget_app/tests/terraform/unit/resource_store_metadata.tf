resource "microsoft365_graph_beta_device_and_app_management_win_get_app" "store_metadata" {
  package_identifier              = "9NZVDKPMR9RD"
  automatically_generate_metadata = true
  notes                           = "unit-test-winget-auto-metadata"
  role_scope_tag_ids              = ["0"]

  install_experience = {
    run_as_account = "system"
  }
}
