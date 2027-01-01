---
page_title: "microsoft365_graph_beta_applications_on_premises_connector_group Resource - terraform-provider-microsoft365"
subcategory: "Applications"

description: |-
  Manages a Microsoft Entra Application Proxy connector group using the Microsoft Graph beta /onPremisesPublishingProfiles/applicationProxy/connectorGroups endpoint. New connector groups are managed normally and are deleted from Microsoft Graph when the Terraform resource is destroyed. Use microsoft365_graph_beta_applications_on_premises_default_connector_group for the tenant default connector group. Importing the default into this resource is deprecated and shows a warning; destroy then removes it from Terraform state only. The region value is preserved from the API response, including observed values such as japan that are not currently listed in Microsoft Graph beta metadata.
---

# microsoft365_graph_beta_applications_on_premises_connector_group (Resource)

Manages a Microsoft Entra Application Proxy connector group using the Microsoft Graph beta `/onPremisesPublishingProfiles/applicationProxy/connectorGroups` endpoint. New connector groups are managed normally and are deleted from Microsoft Graph when the Terraform resource is destroyed. Use `microsoft365_graph_beta_applications_on_premises_default_connector_group` for the tenant default connector group. Importing the default into this resource is deprecated and shows a warning; destroy then removes it from Terraform state only. The `region` value is preserved from the API response, including observed values such as `japan` that are not currently listed in Microsoft Graph beta metadata.

## Microsoft Documentation

- [connectorGroup resource type](https://learn.microsoft.com/en-us/graph/api/resources/connectorgroup?view=graph-rest-beta)
- [Create connectorGroup](https://learn.microsoft.com/en-us/graph/api/connectorgroup-post?view=graph-rest-beta&tabs=http)

## Microsoft Graph API Permissions

The following client `application` permissions are needed in order to use this resource:

**Required:**
- `Directory.ReadWrite.All`

**Optional:**
- `None` `[N/A]`

## API Behavior Notes

This resource uses Microsoft Graph beta Application Proxy connector group endpoints:

- `POST /onPremisesPublishingProfiles/applicationProxy/connectorGroups`
- `GET /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroup-id}`
- `PATCH /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroup-id}`
- `DELETE /onPremisesPublishingProfiles/applicationProxy/connectorGroups/{connectorGroup-id}`

Microsoft Graph beta metadata lists `connectorGroupRegion` values `nam`, `eur`, `aus`, `asia`, `ind`, and `unknownFutureValue`. The `unknownFutureValue` value is the Microsoft Graph evolvable enum sentinel and is accepted by the Terraform schema for API compatibility; normal configurations should use a concrete region value. Direct API verification on 2026-07-05 returned the tenant default connector group with `region = "japan"`, which is not currently listed in beta metadata or represented by the generated SDK enum. The provider preserves that raw API value in state.

Direct API verification on 2026-07-05 also observed:

- `POST /connectorGroups` returned HTTP `200` with a connector group body, not the `201 Created` status shown in Microsoft Learn.
- Newly created connector groups returned `isDefault = false`.
- Importing the existing tenant default connector group returned `isDefault = true` and `region = "japan"`.
- Sending `connectorGroupType = "applicationProxy"` or `isDefault = true` in the create body did not fail, but Microsoft Graph ignored those read-only values and returned the system-managed values.
- `PATCH` for `name` or `region` returned HTTP `204` with no response body.

Microsoft Graph only allows `region` to be changed while no connectors or applications are assigned to the connector group.

Use `microsoft365_graph_beta_applications_on_premises_default_connector_group` to manage the tenant default connector group (`isDefault = true`). Importing the default into this resource is deprecated: every read shows a warning, and destroy removes it from Terraform state only without deleting it.

To migrate, stop managing the default with this resource, then add the new resource, which adopts the default without an import:

```terraform
removed {
  from = microsoft365_graph_beta_applications_on_premises_connector_group.default

  lifecycle {
    destroy = false
  }
}

resource "microsoft365_graph_beta_applications_on_premises_default_connector_group" "default" {
}
```

## Example Usage

### Minimal Connector Group

```terraform
resource "microsoft365_graph_beta_applications_on_premises_connector_group" "minimal" {
  name = "Example Connector Group"
}
```

### Connector Group With Region

```terraform
resource "microsoft365_graph_beta_applications_on_premises_connector_group" "with_region" {
  name   = "Example Connector Group - North America"
  region = "nam"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) The name associated with the connector group.

### Optional

- `region` (String) The region the connector group is assigned to and optimizes traffic for. Microsoft Graph beta metadata lists `nam`, `eur`, `aus`, `asia`, `ind`, and `unknownFutureValue`. The `unknownFutureValue` value is the Microsoft Graph evolvable enum sentinel and is accepted for API compatibility; normal configurations should use a concrete region value. Direct API verification on 2026-07-05 also observed `japan` on the default connector group, even though that value is absent from beta metadata and the generated SDK enum. Region can only be changed while no connectors or applications are assigned to the connector group.
- `timeouts` (Attributes) (see [below for nested schema](#nestedatt--timeouts))

### Read-Only

- `connector_group_type` (String) The connector group type returned by Microsoft Graph. Direct beta metadata currently lists `applicationProxy`.
- `id` (String) The unique identifier of the connector group.
- `is_default` (Boolean) Indicates whether this is the default connector group. Only one connector group can be the default connector group, and this value is set by Microsoft Graph. If this value is `true`, Terraform destroy removes the resource from state only and does not attempt to delete the remote default connector group.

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
#!/bin/sh

terraform import microsoft365_graph_beta_applications_on_premises_connector_group.example "00000000-0000-0000-0000-000000000000"
```
