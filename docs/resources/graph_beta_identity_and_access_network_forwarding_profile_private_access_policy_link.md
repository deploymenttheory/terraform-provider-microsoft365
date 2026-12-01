---
page_title: "microsoft365_graph_beta_identity_and_access_network_forwarding_profile_private_access_policy_link Resource - terraform-provider-microsoft365"
subcategory: "Identity and Access"
description: |-
  Links one Global Secure Access Private Access forwarding policy (app or DNS policy) to a private forwarding profile using the policies@delta collection of /networkAccess/forwardingProfiles/{id} or /networkAccess/deviceForwardingProfiles/{id}. Graph only supports adding and removing links, so every argument forces replacement.
---

# microsoft365_graph_beta_identity_and_access_network_forwarding_profile_private_access_policy_link (Resource)

Links one Global Secure Access Private Access forwarding policy (app or DNS policy) to a private forwarding profile using the `policies@delta` collection of `/networkAccess/forwardingProfiles/{id}` or `/networkAccess/deviceForwardingProfiles/{id}`. Graph only supports adding and removing links, so every argument forces replacement.

## Microsoft Documentation

- [What is Global Secure Access?](https://learn.microsoft.com/en-us/entra/global-secure-access/overview-what-is-global-secure-access)
- [Traffic forwarding profiles](https://learn.microsoft.com/en-us/entra/global-secure-access/concept-traffic-forwarding)
- [Private Access traffic forwarding profile](https://learn.microsoft.com/en-us/entra/global-secure-access/how-to-manage-private-access-profile)
- [forwardingPolicyLink resource type](https://learn.microsoft.com/en-us/graph/api/resources/networkaccess-forwardingpolicylink?view=graph-rest-beta)

## Microsoft Graph API

This resource uses Microsoft Graph beta:

- Read: `GET /networkAccess/forwardingProfiles/{id}?$expand=policies($expand=policy)` (or `/networkAccess/deviceForwardingProfiles/{id}` when `profile_type = "device"`).
- Create and destroy: `PATCH` the same profile with a `policies@delta` entry that adds the link, or removes it with `@removed`.

## Microsoft Graph API Permissions

The following client `application` permissions are needed in order to use this resource:

**Required:**
- `NetworkAccess.Read.All`
- `NetworkAccess.ReadWrite.All`

**Optional:**
- `None` `[N/A]`

## Behavior Notes

- Graph cannot update a link, so every argument forces replacement. Replacement removes the link, waits for the removal to propagate, then adds it again with a new `policy_link_id`.
- New custom user profiles are linked automatically to every Private Access app policy (priority `65000`). Create adopts that link when it matches, and otherwise replaces it, restoring the old link if the add fails. If the `config_type` differs, create fails without writing. Microsoft does not recreate removed automatic links.
- Changing `config_type` does not work with `create_before_destroy`, because the old link is still in place when the new one is created.
- If the link is re-added outside Terraform, refresh finds it again by `forwarding_policy_id`.
- Links are eventually consistent; create and destroy wait for three consecutive matching reads.
- Do not manage the same link with `microsoft365_graph_beta_identity_and_access_network_forwarding_profile_policy_link` too. That resource only toggles `state`, and destroying it does not remove the link.

## Example Usage

```terraform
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
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `config_type` (String) Link configuration type. Possible values are `appPolicy` and `dnsPolicy`. `dnsPolicy` uses the same payload as `appPolicy` but has not been verified against a live tenant.
- `forwarding_policy_id` (String) ID of the Private Access forwarding policy to link. This is the forwardingPolicy ID, not the application or service principal ID.
- `forwarding_profile_id` (String) ID of the private forwarding profile to link the policy to.

### Optional

- `priority` (Number) Link priority, 1-65000 (the Entra admin center offers 100-64999). If omitted, an adopted automatic link keeps `65000` and a new link has none.
- `profile_type` (String) Forwarding profile kind. `user` (default) targets `/networkAccess/forwardingProfiles`; `device` targets the Device Access `/networkAccess/deviceForwardingProfiles`.
- `state` (String) Link state. Possible values are `enabled` (default) and `disabled`.
- `timeouts` (Attributes) (see [below for nested schema](#nestedatt--timeouts))

### Read-Only

- `id` (String) Terraform identifier in `{forwarding_profile_id}/{policy_link_id}` format.
- `policy_link_id` (String) ID of the forwardingPolicyLink object. Graph issues a new ID whenever the link is removed and re-added.

<a id="nestedatt--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `create` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours).
- `delete` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Setting a timeout for a Delete operation is only applicable if changes are saved into state before the destroy operation occurs.
- `read` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Read operations occur during any refresh or planning operation when refresh is enabled.
- `update` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours).

## Import

Import is supported using the following syntax:

```shell
#!/bin/bash
# User forwarding profile: {forwarding_profile_id}/{policy_link_id}
terraform import microsoft365_graph_beta_identity_and_access_network_forwarding_profile_private_access_policy_link.app 00000000-0000-0000-0000-000000000001/00000000-0000-0000-0000-000000000010

# Explicit profile type: {user|device}/{forwarding_profile_id}/{policy_link_id}
terraform import microsoft365_graph_beta_identity_and_access_network_forwarding_profile_private_access_policy_link.device device/00000000-0000-0000-0000-000000000003/00000000-0000-0000-0000-000000000011
```
