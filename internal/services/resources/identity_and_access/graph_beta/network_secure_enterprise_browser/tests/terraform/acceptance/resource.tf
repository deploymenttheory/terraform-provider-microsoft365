resource "microsoft365_graph_beta_identity_and_access_network_secure_enterprise_browser" "test" {
  internet_access = {
    is_enabled = var.internet_access_enabled
  }
  private_access = {
    is_enabled = var.private_access_enabled
  }
}
