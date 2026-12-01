// REF: https://learn.microsoft.com/en-us/graph/api/resources/crosstenantidentitysyncpolicypartner?view=graph-rest-beta
package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// CrossTenantAccessPartnerSyncSettingsResourceModel represents the identity synchronization policy of a partner tenant.
type CrossTenantAccessPartnerSyncSettingsResourceModel struct {
	ID               types.String                      `tfsdk:"id"`
	TenantID         types.String                      `tfsdk:"tenant_id"`
	DisplayName      types.String                      `tfsdk:"display_name"`
	UserSyncInbound  *CrossTenantUserSyncInboundModel  `tfsdk:"user_sync_inbound"`
	GroupSyncInbound *CrossTenantGroupSyncInboundModel `tfsdk:"group_sync_inbound"`
	Timeouts         timeouts.Value                    `tfsdk:"timeouts"`
}

// CrossTenantUserSyncInboundModel represents the inbound user synchronization setting.
type CrossTenantUserSyncInboundModel struct {
	IsSyncAllowed types.Bool `tfsdk:"is_sync_allowed"`
}

// CrossTenantGroupSyncInboundModel represents the inbound group synchronization setting.
type CrossTenantGroupSyncInboundModel struct {
	IsSyncAllowed types.Bool `tfsdk:"is_sync_allowed"`
}
