package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ValidateConfig rejects group synchronization without user synchronization at plan time.
//
// Graph returns 400 "Group sync is not allowed without User sync." for a PUT or PATCH that leaves
// groupSyncInbound.isSyncAllowed true while userSyncInbound.isSyncAllowed is false or unset. Only an explicit user
// false is rejected here: an omitted user flag is unmanaged and the stored value may already allow sync, so Graph
// decides at apply time. Unknown values are skipped so computed flags still validate at apply time.
func (r *CrossTenantAccessPartnerSyncSettingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	groupPath := path.Root("group_sync_inbound").AtName("is_sync_allowed")
	var groupSync, userSync types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, groupPath, &groupSync)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("user_sync_inbound").AtName("is_sync_allowed"), &userSync)...)
	if resp.Diagnostics.HasError() || groupSync.IsNull() || groupSync.IsUnknown() || !groupSync.ValueBool() || userSync.IsNull() || userSync.IsUnknown() {
		return
	}
	if !userSync.ValueBool() {
		resp.Diagnostics.AddAttributeError(groupPath, "Group sync requires user sync", "Set user_sync_inbound.is_sync_allowed to true to allow group synchronization.")
	}
}
