# Users also need the Microsoft Edge policy "Enable secure network access (preview)" and the matching traffic
# forwarding profiles assigned. Omit a setting to leave its tenant value unchanged.
resource "microsoft365_graph_beta_identity_and_access_network_secure_enterprise_browser" "example" {
  internet_access_enabled = true
  private_access_enabled  = true
}
