---
page_title: "microsoft365_teams_admin_api_microsoft_teams_teams_media_connectivity_policy List Resource - terraform-provider-microsoft365"
subcategory: "Microsoft Teams"

description: |-
  Lists custom Teams media connectivity policies through the Teams Admin API. Use terraform query to discover the full Tag:<name> identities for import.
---

# microsoft365_teams_admin_api_microsoft_teams_teams_media_connectivity_policy (List Resource)

Lists custom Teams media connectivity policies through the Teams Admin API. Use `terraform query` to discover the full `Tag:<name>` identities for import.

Use the list resource to discover existing Teams media connectivity policies and obtain their identities for Terraform import.

## Microsoft Documentation

- [Teams media connectivity policy documentation](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/get-csteamsmediaconnectivitypolicy)
- [Application-based authentication in Teams](https://learn.microsoft.com/en-us/microsoftteams/teams-powershell-application-authentication)

## Teams Admin API Permissions

**Required:**

- An application identity authorized to read Teams media connectivity policies in the target tenant.
- Provider configuration with `cloud = "public"` and either `auth_method = "client_secret"` or `auth_method = "client_certificate"`.

## Version History

| Version | Status | Notes |
|---------|--------|-------|
| v1.9.0 | Experimental | Initial release |

## Example Usage

### Maximal managed-resource example

```terraform
resource "microsoft365_teams_admin_api_microsoft_teams_teams_media_connectivity_policy" "example" {
  name              = "terraform-teams-media-connectivity-policy"
  direct_connection = "Disabled"

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
```

## Important Notes

### Policy discovery

- List results include named policies with a `Tag:<name>` identity that Terraform can import.
- Set `include_resource = true` to return the settings alongside the policy identity.
