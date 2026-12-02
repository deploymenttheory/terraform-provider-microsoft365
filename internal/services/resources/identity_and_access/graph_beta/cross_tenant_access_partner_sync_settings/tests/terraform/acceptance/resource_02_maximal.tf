# ==============================================================================
# Cross-Tenant Access Partner Sync Settings - Maximal
#
# Display name with inbound user and group synchronization, as used by a multitenant organization.
# The partner configuration is the prerequisite and is hard-deleted on destroy.
# ==============================================================================

resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings" "partner" {
  tenant_id   = "6babcaad-604b-40ac-a9d7-9fd97c0b779f"
  hard_delete = true

  b2b_collaboration_outbound = {
    users_and_groups = {
      access_type = "allowed"
      targets = [
        {
          target      = "AllUsers"
          target_type = "user"
        }
      ]
    }
    applications = {
      access_type = "allowed"
      targets = [
        {
          target      = "AllApplications"
          target_type = "application"
        }
      ]
    }
  }
}

resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "test" {
  tenant_id    = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings.partner.tenant_id
  display_name = "acc-test partner sync"

  user_sync_inbound = {
    is_sync_allowed = true
  }

  group_sync_inbound = {
    is_sync_allowed = true
  }
}
