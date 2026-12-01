# Unmanaged: both blocks present without is_sync_allowed, so the stored values are kept and read into state.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "test" {
  tenant_id = "12345678-1234-1234-1234-123456789012"

  user_sync_inbound  = {}
  group_sync_inbound = {}
}
