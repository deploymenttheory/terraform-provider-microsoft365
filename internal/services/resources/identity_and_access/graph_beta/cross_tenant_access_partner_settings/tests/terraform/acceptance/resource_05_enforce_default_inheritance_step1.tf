# ==============================================================================
# Cross-Tenant Access Partner Settings - Enforce Default Inheritance (Step 1)
#
# Step 1: Only outbound B2B collaboration is partner-specific. Every other
# top-level setting, including automatic user consent, inherits the tenant
# default. Automatic user consent is non-nullable in Graph, so inheritance is
# sent as both flags null rather than a null object (issue #5023).
# ==============================================================================

resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings" "test" {
  tenant_id                   = "a22ff489-2ea9-48de-8d58-fa130b532d5d"
  hard_delete                 = true
  enforce_default_inheritance = true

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
