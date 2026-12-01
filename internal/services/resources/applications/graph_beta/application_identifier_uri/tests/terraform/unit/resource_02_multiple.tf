# Two identifier URIs of the same application, written in parallel
resource "microsoft365_graph_beta_applications_application_identifier_uri" "uri1" {
  application_id = "11111111-1111-1111-1111-111111111111"
  identifier_uri = "api://11111111-1111-1111-1111-111111111111"
}

resource "microsoft365_graph_beta_applications_application_identifier_uri" "uri2" {
  application_id = "11111111-1111-1111-1111-111111111111"
  identifier_uri = "https://contoso.com/identifier-uri-test"
}
