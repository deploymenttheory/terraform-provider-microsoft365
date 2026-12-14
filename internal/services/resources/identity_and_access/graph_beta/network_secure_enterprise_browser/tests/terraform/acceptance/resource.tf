variable "internet_access_enabled" {
  type = bool
}

variable "private_access_enabled" {
  type = bool
}

resource "microsoft365_graph_beta_identity_and_access_network_secure_enterprise_browser" "test" {
  internet_access_enabled = var.internet_access_enabled
  private_access_enabled  = var.private_access_enabled
}
