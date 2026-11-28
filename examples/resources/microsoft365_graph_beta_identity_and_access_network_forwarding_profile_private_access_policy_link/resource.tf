# Private Access app with Device Access enabled.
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

# Graph links each app's forwarding policy to the default Private Access profile.
data "microsoft365_graph_beta_identity_and_access_network_forwarding_profile_policy_link" "domain_controllers" {
  forwarding_profile_name = "Private access traffic forwarding profile"
  policy_name             = "Private Access Policy for App ${microsoft365_graph_beta_applications_application.domain_controllers.app_id}"

  depends_on = [microsoft365_graph_beta_applications_application_on_premises_publishing.domain_controllers]
}

resource "microsoft365_graph_beta_groups_group" "private_access" {
  display_name     = "Private Access - domain controllers"
  mail_nickname    = "private-access-domain-controllers"
  mail_enabled     = false
  security_enabled = true
}

# User forwarding profile.
resource "microsoft365_graph_beta_identity_and_access_network_forwarding_profile" "domain_controllers" {
  name                    = "Private Access - domain controllers"
  traffic_forwarding_type = "private"
  priority                = 150
  state                   = "enabled"

  assignment_rules = {
    membership = "enumerated"
    group_ids  = [microsoft365_graph_beta_groups_group.private_access.id]
    platforms  = ["windows"]
  }
}

resource "microsoft365_graph_beta_identity_and_access_network_forwarding_profile_private_access_policy_link" "user" {
  forwarding_profile_id = microsoft365_graph_beta_identity_and_access_network_forwarding_profile.domain_controllers.id
  forwarding_policy_id  = data.microsoft365_graph_beta_identity_and_access_network_forwarding_profile_policy_link.domain_controllers.policy_id
  config_type           = "appPolicy"
  priority              = 120
}

# Device Access profile.
resource "microsoft365_graph_beta_groups_group" "device_access" {
  display_name     = "Device Access - domain controllers"
  mail_nickname    = "device-access-domain-controllers"
  mail_enabled     = false
  security_enabled = true
}

resource "microsoft365_graph_beta_identity_and_access_network_device_forwarding_profile" "domain_controllers" {
  name     = "Device Access - domain controllers"
  priority = 180
  state    = "enabled"

  assignment_rules = {
    membership = "enumerated"
    group_ids  = [microsoft365_graph_beta_groups_group.device_access.id]
    platforms  = ["windows"]
  }
}

resource "microsoft365_graph_beta_identity_and_access_network_forwarding_profile_private_access_policy_link" "device" {
  forwarding_profile_id = microsoft365_graph_beta_identity_and_access_network_device_forwarding_profile.domain_controllers.id
  profile_type          = "device"
  forwarding_policy_id  = data.microsoft365_graph_beta_identity_and_access_network_forwarding_profile_policy_link.domain_controllers.policy_id
  config_type           = "appPolicy"
}
