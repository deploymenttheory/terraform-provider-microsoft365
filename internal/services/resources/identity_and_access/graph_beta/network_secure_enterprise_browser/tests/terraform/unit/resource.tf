resource "microsoft365_graph_beta_identity_and_access_network_secure_enterprise_browser" "test" {
  internet_access = {
    is_enabled = true
  }
  private_access = {
    is_enabled = false
  }
}
