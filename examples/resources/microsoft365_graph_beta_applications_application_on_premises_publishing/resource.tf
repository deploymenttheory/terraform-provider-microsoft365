# Private Access app that Device Access profiles can use.
resource "microsoft365_graph_beta_applications_application" "domain_controllers" {
  display_name = "Domain controllers"
}

resource "microsoft365_graph_beta_applications_service_principal" "domain_controllers" {
  app_id = microsoft365_graph_beta_applications_application.domain_controllers.app_id
}

resource "microsoft365_graph_beta_applications_application_on_premises_publishing" "domain_controllers" {
  application_id                = microsoft365_graph_beta_applications_application.domain_controllers.id
  application_type              = "nonwebapp"
  is_on_prem_publishing_enabled = true
  is_accessible_via_ztna_client = true
  is_device_access_enabled      = true

  depends_on = [microsoft365_graph_beta_applications_service_principal.domain_controllers]
}

resource "microsoft365_graph_beta_applications_on_premises_ip_application_segment" "ldap" {
  application_object_id = microsoft365_graph_beta_applications_application.domain_controllers.id
  destination_host      = "dc01.example.com"
  destination_type      = "fqdn"
  ports                 = ["389-389", "636-636"]
  protocol              = ["tcp"]

  depends_on = [microsoft365_graph_beta_applications_application_on_premises_publishing.domain_controllers]
}
