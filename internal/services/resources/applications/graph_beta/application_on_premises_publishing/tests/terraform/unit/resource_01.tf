resource "microsoft365_graph_beta_applications_application_on_premises_publishing" "test" {
  application_id                = "11111111-1111-1111-1111-111111111111"
  internal_url                  = "https://intranet.contoso.local/"
  external_url                  = "https://intranet-contoso.msappproxy.net/"
  external_authentication_type  = "aadPreAuthentication"
  application_server_timeout    = "default"
  is_on_prem_publishing_enabled = true
  is_secure_cookie_enabled      = false
}
