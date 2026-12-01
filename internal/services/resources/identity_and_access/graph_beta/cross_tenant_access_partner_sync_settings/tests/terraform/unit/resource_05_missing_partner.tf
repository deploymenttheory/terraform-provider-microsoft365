# Partner tenant without a partner configuration.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "test" {
  tenant_id = "00000000-0000-0000-0000-000000000404"

  user_sync_inbound = {
    is_sync_allowed = true
  }
}
