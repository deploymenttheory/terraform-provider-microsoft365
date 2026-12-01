# Inbound user synchronization only. Omitting group_sync_inbound leaves group synchronization unset;
# removing the block from an existing configuration clears it.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "fabrikam" {
  tenant_id = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings.fabrikam.tenant_id

  user_sync_inbound = {
    is_sync_allowed = true
  }
}
