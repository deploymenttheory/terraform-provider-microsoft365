package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource converts the Terraform model to a CrossTenantIdentitySyncPolicyPartner request body.
//
// Create (PUT) carries tenantId and omits an unset group_sync_inbound. Update (PATCH) leaves tenantId out and
// sends groupSyncInbound as null when the block is removed, because PATCH merges and would otherwise keep the old value.
//
// An unmanaged is_sync_allowed (null or unknown in the plan) omits its whole userSyncInbound or groupSyncInbound object,
// so PATCH keeps the stored value. An object without isSyncAllowed must never be sent: isSyncAllowed is non-nullable
// in the Graph schema, yet Graph accepts {} with 204 and stores null. For groupSyncInbound every later GET then embeds
// an InternalServerError ("isSyncAllowed[Nullable=False] ... has a null value"); for userSyncInbound DELETE returned
// 404 while GET kept returning the policy. See tests/responses/validate_create/live_identity_sync_optional_bools.json.
// User and group settings always travel in the same request: Graph rejects group sync without user sync, so a
// PATCH carrying only one of them can fail depending on the stored value of the other.
//
// Reference: https://learn.microsoft.com/en-us/graph/api/crosstenantidentitysyncpolicypartner-update?view=graph-rest-beta
func constructResource(ctx context.Context, data *CrossTenantAccessPartnerSyncSettingsResourceModel, isCreate bool) (graphmodels.CrossTenantIdentitySyncPolicyPartnerable, error) {
	tflog.Debug(ctx, fmt.Sprintf("Constructing %s resource from model", ResourceName))

	requestBody := graphmodels.NewCrossTenantIdentitySyncPolicyPartner()

	if isCreate {
		convert.FrameworkToGraphString(data.TenantID, requestBody.SetTenantId)
	}
	convert.FrameworkToGraphString(data.DisplayName, requestBody.SetDisplayName)

	if data.UserSyncInbound != nil && isManaged(data.UserSyncInbound.IsSyncAllowed) {
		userSyncInbound := graphmodels.NewCrossTenantUserSyncInbound()
		convert.FrameworkToGraphBool(data.UserSyncInbound.IsSyncAllowed, userSyncInbound.SetIsSyncAllowed)
		requestBody.SetUserSyncInbound(userSyncInbound)
	}

	switch {
	case data.GroupSyncInbound != nil && isManaged(data.GroupSyncInbound.IsSyncAllowed):
		groupSyncInbound := graphmodels.NewCrossTenantGroupSyncInbound()
		convert.FrameworkToGraphBool(data.GroupSyncInbound.IsSyncAllowed, groupSyncInbound.SetIsSyncAllowed)
		requestBody.SetGroupSyncInbound(groupSyncInbound)
	case data.GroupSyncInbound != nil:
		// Block present with an unmanaged flag: omit groupSyncInbound so the stored value is kept.
	case !isCreate:
		requestBody.SetAdditionalData(map[string]any{"groupSyncInbound": nil})
	}

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{"error": err.Error()})
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished constructing %s resource", ResourceName))

	return requestBody, nil
}

// isManaged reports whether a planned is_sync_allowed has a value to send.
func isManaged(value types.Bool) bool {
	return !value.IsNull() && !value.IsUnknown()
}
