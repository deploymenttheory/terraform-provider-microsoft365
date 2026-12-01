# Multitenant organization (MTO): allow inbound user and group synchronization from a partner tenant.
# The partner configuration must exist first, so reference its tenant_id to order the two resources.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings" "contoso" {
  tenant_id = "12345678-1234-1234-1234-123456789012"
}

resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "contoso" {
  tenant_id    = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings.contoso.tenant_id
  display_name = "Contoso MTO sync"

  user_sync_inbound = {
    is_sync_allowed = true
  }

  group_sync_inbound = {
    is_sync_allowed = true
  }
}
