# Maximal: display name with inbound user and group synchronization, as used by a multitenant organization.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "test" {
  tenant_id    = "12345678-1234-1234-1234-123456789012"
  display_name = "Contoso partner sync"

  user_sync_inbound = {
    is_sync_allowed = true
  }

  group_sync_inbound = {
    is_sync_allowed = true
  }
}
