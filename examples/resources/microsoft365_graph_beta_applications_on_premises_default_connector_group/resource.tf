# Adopt the tenant default connector group without changing it
resource "microsoft365_graph_beta_applications_on_premises_default_connector_group" "default" {
}

# Or manage its name and region
# resource "microsoft365_graph_beta_applications_on_premises_default_connector_group" "default" {
#   name   = "Default"
#   region = "asia"
# }

resource "microsoft365_graph_beta_applications_on_premises_connector_group_assignment" "example" {
  application_id     = "11111111-1111-1111-1111-111111111111"
  connector_group_id = microsoft365_graph_beta_applications_on_premises_default_connector_group.default.id
}
