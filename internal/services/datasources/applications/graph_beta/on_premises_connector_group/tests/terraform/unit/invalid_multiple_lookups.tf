data "microsoft365_graph_beta_applications_on_premises_connector_group" "test" {
  name       = "unit-test-connector-group"
  is_default = true
}
