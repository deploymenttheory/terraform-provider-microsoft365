---
page_title: "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings Resource - terraform-provider-microsoft365"
subcategory: "Identity and Access"
description: |-
  Manages the cross-tenant identity synchronization policy for a partner tenant in Microsoft Entra ID using the /policies/crossTenantAccessPolicy/partners/{id}/identitySynchronization endpoint. One resource manages inbound user and group synchronization together, because Graph stores both in a single policy object. This is the configuration Microsoft Entra multitenant organization (MTO) and cross-tenant synchronization use to allow a partner tenant to sync users and groups into your tenant.
  The partner configuration (microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings) must exist first.
---

# microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings (Resource)

Manages the cross-tenant identity synchronization policy for a partner tenant in Microsoft Entra ID using the `/policies/crossTenantAccessPolicy/partners/{id}/identitySynchronization` endpoint. One resource manages inbound user and group synchronization together, because Graph stores both in a single policy object. This is the configuration Microsoft Entra multitenant organization (MTO) and cross-tenant synchronization use to allow a partner tenant to sync users and groups into your tenant.

The partner configuration (`microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings`) must exist first.

## Microsoft Documentation

- [crossTenantIdentitySyncPolicyPartner resource type](https://learn.microsoft.com/en-us/graph/api/resources/crosstenantidentitysyncpolicypartner?view=graph-rest-beta)
- [Create identitySynchronization](https://learn.microsoft.com/en-us/graph/api/crosstenantaccesspolicyconfigurationpartner-put-identitysynchronization?view=graph-rest-beta&tabs=http)
- [Get crossTenantIdentitySyncPolicyPartner](https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-get?view=graph-rest-beta&tabs=http)
- [Update crossTenantIdentitySyncPolicyPartner](https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-update?view=graph-rest-beta&tabs=http)
- [Delete crossTenantIdentitySyncPolicyPartner](https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-delete?view=graph-rest-beta&tabs=http)
- [Multitenant organization identity provisioning](https://learn.microsoft.com/en-us/entra/identity/multi-tenant-organizations/multi-tenant-organization-overview)

## Microsoft Graph API Permissions

The following client `application` permissions are needed in order to use this resource:

**Required:**
- `Policy.Read.All`
- `Policy.ReadWrite.CrossTenantAccess`

## Version History

| Version | Status | Notes |
|---------|--------|-------|
| v1.8.0 | Experimental | Initial release. Replaces the separate partner user sync settings and partner group sync settings resources, which wrote to the same Graph endpoint and conflicted |

## Important Notes

- **One policy per partner**: Microsoft Graph stores inbound user and group synchronization in a single identity synchronization policy per partner tenant. This resource manages both settings so they are written together.
- **Partner configuration required**: The partner must already have a cross-tenant access configuration, for example from `microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings`. Without one, Graph returns 404 "Unable to read the company information from the directory." Reference the partner resource's `tenant_id` so Terraform creates it first.
- **Create Behavior**: Create uses PUT on `/policies/crossTenantAccessPolicy/partners/{tenantId}/identitySynchronization`. PUT only creates: if a policy already exists for the partner, Graph returns 409 and the existing policy must be imported instead.
- **Update Behavior**: Update uses PATCH with user and group settings in one request. Removing `group_sync_inbound` from the configuration sends `groupSyncInbound: null`, which clears group synchronization.
- **Group sync requires user sync**: Graph rejects `group_sync_inbound.is_sync_allowed = true` unless user synchronization is also allowed. The provider rejects an explicit `user_sync_inbound.is_sync_allowed = false` at plan time; when the user flag is omitted, Graph checks the stored value at apply time.
- **Omitted `is_sync_allowed`**: Both flags are optional. An omitted flag is not managed: the provider sends no `userSyncInbound` or `groupSyncInbound` object for it, Graph keeps the stored value, and that value is read into state without a planned change. Removing a flag from an existing configuration stops managing it but does not change it. The provider never sends an object without `isSyncAllowed`: Graph accepts one but stores null in a non-nullable property, after which reads of the policy fail.
- **Read consistency**: After create and update, the provider waits until consecutive reads return the configured values, because Graph can briefly return the previous values.
- **Delete Behavior**: Delete removes the policy, then waits until three consecutive reads return 404. Graph can keep returning the policy for around 15 seconds after the delete is accepted.
- **Migrating from the previous resources**: Remove `..._partner_user_sync_settings` and `..._partner_group_sync_settings` from state without destroying them, then import this resource by partner tenant ID. See the migration example below.

## Example Usage

### User and Group Synchronization (Multitenant Organization)

```terraform
# Multitenant organization (MTO): allow inbound user and group synchronization from a partner tenant.
# The partner configuration must exist first, so reference its tenant_id to order the two resources.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings" "contoso" {
  tenant_id = "12345678-1234-1234-1234-123456789012"
}

resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "contoso" {
  tenant_id    = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings.contoso.tenant_id
  display_name = "Contoso MTO sync"

  user_sync_inbound = {
    is_sync_allowed = true
  }

  group_sync_inbound = {
    is_sync_allowed = true
  }
}
```

### User Synchronization Only

```terraform
# Inbound user synchronization only. Omitting group_sync_inbound leaves group synchronization unset;
# removing the block from an existing configuration clears it.
resource "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings" "fabrikam" {
  tenant_id = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings.fabrikam.tenant_id

  user_sync_inbound = {
    is_sync_allowed = true
  }
}
```

### Migrating from the Separate User and Group Sync Resources

```terraform
# Migrating from the separate partner user and group sync settings resources.
# Remove the old resources from state without destroying the remote policy, then import it into this resource.
removed {
  from = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_user_sync_settings.contoso

  lifecycle {
    destroy = false
  }
}

removed {
  from = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_group_sync_settings.contoso

  lifecycle {
    destroy = false
  }
}

import {
  to = microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings.contoso
  id = "12345678-1234-1234-1234-123456789012"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `tenant_id` (String) The tenant ID of the partner Microsoft Entra organization. A partner configuration for this tenant must already exist. Changing this forces a new resource.
- `user_sync_inbound` (Attributes) Determines whether users are synchronized from the partner tenant to your tenant. (see [below for nested schema](#nestedatt--user_sync_inbound))

### Optional

- `display_name` (String) Display name for the cross-tenant identity synchronization policy. Use the name of the partner Microsoft Entra tenant to easily identify the policy.
- `group_sync_inbound` (Attributes) Determines whether groups are synchronized from the partner tenant to your tenant. Group synchronization requires user synchronization: `is_sync_allowed = true` is only valid when `user_sync_inbound.is_sync_allowed` is also `true`. Omit the block to leave group synchronization unset; removing it from an existing configuration clears the setting. An empty block (`group_sync_inbound = {}`) leaves the existing setting unmanaged instead. (see [below for nested schema](#nestedatt--group_sync_inbound))
- `timeouts` (Attributes) (see [below for nested schema](#nestedatt--timeouts))

### Read-Only

- `id` (String) The unique identifier for the identity synchronization policy. This is the same as the `tenant_id`.

<a id="nestedatt--user_sync_inbound"></a>
### Nested Schema for `user_sync_inbound`

Optional:

- `is_sync_allowed` (Boolean) Specifies whether users can be synchronized from the partner tenant. When set to `false`, any current user synchronization from the partner tenant to your tenant stops. This has no impact on existing users who have already been synchronized. When omitted, the setting is not managed: the existing value is kept and read into state, and no `userSyncInbound` object is sent.


<a id="nestedatt--group_sync_inbound"></a>
### Nested Schema for `group_sync_inbound`

Optional:

- `is_sync_allowed` (Boolean) Specifies whether groups can be synchronized from the partner tenant. When set to `false`, any current group synchronization from the partner tenant to your tenant stops. This has no impact on existing groups that have already been synchronized. When omitted, the setting is not managed: the existing value is kept and read into state, and no `groupSyncInbound` object is sent.


<a id="nestedatt--timeouts"></a>
### Nested Schema for `timeouts`

Optional:

- `create` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours).
- `delete` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Setting a timeout for a Delete operation is only applicable if changes are saved into state before the destroy operation occurs.
- `read` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours). Read operations occur during any refresh or planning operation when refresh is enabled.
- `update` (String) A string that can be [parsed as a duration](https://pkg.go.dev/time#ParseDuration) consisting of numbers and unit suffixes, such as "30s" or "2h45m". Valid time units are "s" (seconds), "m" (minutes), "h" (hours).

## Import

```shell
# Import by partner tenant ID
terraform import microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings.example "12345678-1234-1234-1234-123456789012"
```
