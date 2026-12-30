# Look up the tenant default connector group
data "microsoft365_graph_beta_applications_on_premises_connector_group" "default" {
  is_default = true
}

# Look up a connector group by name
data "microsoft365_graph_beta_applications_on_premises_connector_group" "by_name" {
  name = "Example Connector Group"
}

# Look up a connector group by ID
data "microsoft365_graph_beta_applications_on_premises_connector_group" "by_id" {
  id = "00000000-0000-0000-0000-000000000000"
}

# Assign an application to the default connector group
resource "microsoft365_graph_beta_applications_on_premises_connector_group_assignment" "example" {
  application_id     = "11111111-1111-1111-1111-111111111111"
  connector_group_id = data.microsoft365_graph_beta_applications_on_premises_connector_group.default.id
}

output "default_connector_group_id" {
  description = "The ID of the tenant default connector group"
  value       = data.microsoft365_graph_beta_applications_on_premises_connector_group.default.id
}
