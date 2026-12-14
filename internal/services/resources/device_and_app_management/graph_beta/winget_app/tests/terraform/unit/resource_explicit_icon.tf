resource "microsoft365_graph_beta_device_and_app_management_win_get_app" "explicit_icon" {
  package_identifier              = "9NZVDKPMR9RD"
  automatically_generate_metadata = false
  display_name                    = "unit-test-winget-icon"
  description                     = "WinGet acceptance fixture"
  publisher                       = "Mozilla"
  role_scope_tag_ids              = ["0"]

  install_experience = {
    run_as_account = "system"
  }

  large_icon = {
    type  = "image/png"
    value = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jP1sAAAAASUVORK5CYII="
  }
}
