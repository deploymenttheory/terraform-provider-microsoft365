# Migrating from the separate partner user and group sync settings resources.
# Remove the old resources from state without destroying the remote policy, then import it into this resource.
removed {
  from = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_user_sync_settings.contoso

  lifecycle {
    destroy = false
  }
}

removed {
  from = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_group_sync_settings.contoso

  lifecycle {
    destroy = false
  }
}

import {
  to = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings.contoso
  id = "12345678-1234-1234-1234-123456789012"
}
