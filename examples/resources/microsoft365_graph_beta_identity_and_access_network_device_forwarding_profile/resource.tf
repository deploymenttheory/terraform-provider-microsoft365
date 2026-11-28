# Devices in this group reach the domain controllers before Windows sign-in.
resource "microsoft365_graph_beta_groups_group" "device_access" {
  display_name     = "Device Access - domain controllers"
  mail_nickname    = "device-access-domain-controllers"
  mail_enabled     = false
  security_enabled = true
}

resource "microsoft365_graph_beta_identity_and_access_network_device_forwarding_profile" "domain_controllers" {
  name        = "Device Access - domain controllers"
  description = "Private Access before Windows sign-in"
  priority    = 180
  state       = "enabled"

  assignment_rules = {
    membership = "enumerated"
    group_ids  = [microsoft365_graph_beta_groups_group.device_access.id]
    platforms  = ["windows"]
  }
}
