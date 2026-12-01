# Manage only the external collaboration settings. Every other authorization policy
# setting is left out of the PATCH request and keeps its existing value in the tenant.
resource "microsoft365_graph_beta_identity_and_access_authorization_policy" "external_collaboration" {
  allow_invites_from = "adminsAndGuestInviters"
  guest_user_role_id = "2af84b1e-32c8-42b7-82bc-daa82404023b" # Restricted Guest User
}
