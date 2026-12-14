---
page_title: "microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy List Resource - terraform-provider-microsoft365"
subcategory: "Microsoft Teams"

description: |-
  Lists custom Teams app permission policies through the Teams Admin API. Use terraform query to discover the full Tag:<name> identities for import.
---

# microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy (List Resource)

Lists custom Teams app permission policies through the Teams Admin API. Use `terraform query` to discover the full `Tag:<name>` identities for import.

Use the list resource to discover existing Teams app permission policies and obtain their identities for Terraform import.

## Microsoft Documentation

- [Teams app permission policy documentation](https://learn.microsoft.com/en-us/microsoftteams/teams-app-permission-policies)
- [Application-based authentication in Teams](https://learn.microsoft.com/en-us/microsoftteams/teams-powershell-application-authentication)

## Teams Admin API Permissions

**Required:**

- An application identity authorized to read Teams app permission policies in the target tenant.
- Provider configuration with `cloud = "public"` and either `auth_method = "client_secret"` or `auth_method = "client_certificate"`.

## Version History

| Version | Status | Notes |
|---------|--------|-------|
| v1.9.0 | Experimental | Initial release |

## Example Usage

### Maximal managed-resource example

```terraform
variable "microsoft_app_ids" {
  description = "Teams app IDs from the Microsoft catalog to include in this policy."
  type        = set(string)
}

variable "third_party_app_ids" {
  description = "Teams app IDs from the third-party catalog to include in this policy."
  type        = set(string)
}

variable "organization_app_ids" {
  description = "Teams app IDs from the organization catalog to include in this policy."
  type        = set(string)
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy" "maximal" {
  name        = "terraform-app-permission-maximal"
  description = "Custom Teams app permission policy with settings for all three catalogs"

  default_catalog_apps_type = "AllowedAppList"
  default_catalog_apps      = var.microsoft_app_ids

  global_catalog_apps_type = "BlockedAppList"
  global_catalog_apps      = var.third_party_app_ids

  private_catalog_apps_type = "AllowedAppList"
  private_catalog_apps      = var.organization_app_ids

  timeouts = {
    create = "5m"
    read   = "2m"
    update = "5m"
    delete = "5m"
  }
}
```

## Important Notes

### Policy discovery

- List results include named policies with a `Tag:<name>` identity that Terraform can import.
- Set `include_resource = true` to return the settings alongside the policy identity.

### Tenant eligibility

App permission policy discovery requires a tenant that still uses legacy app permission policies.
