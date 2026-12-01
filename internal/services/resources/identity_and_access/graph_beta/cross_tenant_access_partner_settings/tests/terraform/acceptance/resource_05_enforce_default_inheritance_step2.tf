# ==============================================================================
# Cross-Tenant Access Partner Settings - Enforce Default Inheritance (Step 2)
#
# Step 2: Automatic user consent becomes partner-specific. Reverting to step 1
# afterwards must restore its inheritance.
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

  automatic_user_consent_settings = {
    inbound_allowed  = true
    outbound_allowed = true
  }
}
