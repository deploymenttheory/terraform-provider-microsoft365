resource "microsoft365_graph_beta_identity_and_access_authorization_policy" "test" {
  allow_invites_from = "adminsAndGuestInviters"
  guest_user_role_id = "2af84b1e-32c8-42b7-82bc-daa82404023b"
  default_user_role_permissions = {
    allowed_to_create_tenants = false
  }
}
