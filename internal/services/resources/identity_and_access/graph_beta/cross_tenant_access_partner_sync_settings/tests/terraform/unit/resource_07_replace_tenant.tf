# Different partner tenant: forces replacement.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "test" {
  tenant_id = "87654321-4321-4321-4321-210987654321"

  user_sync_inbound = {
    is_sync_allowed = true
  }
}
