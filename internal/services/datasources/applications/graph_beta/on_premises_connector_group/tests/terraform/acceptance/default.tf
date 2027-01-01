data "microsoft365_graph_beta_applications_on_premises_connector_group" "test" {
  is_default = true
}

data "microsoft365_graph_beta_applications_on_premises_connector_group" "by_id" {
  id = data.microsoft365_graph_beta_applications_on_premises_connector_group.test.id
}
