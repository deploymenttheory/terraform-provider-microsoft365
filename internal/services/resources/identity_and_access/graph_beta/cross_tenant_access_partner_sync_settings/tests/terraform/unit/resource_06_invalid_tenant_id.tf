# Invalid tenant ID format.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "test" {
  tenant_id = "not-a-guid"

  user_sync_inbound = {
    is_sync_allowed = true
  }
}
