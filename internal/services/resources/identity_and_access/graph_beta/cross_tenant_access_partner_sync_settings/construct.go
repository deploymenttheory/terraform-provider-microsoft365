package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource converts the Terraform model to a CrossTenantIdentitySyncPolicyPartner request body.
//
// Create (PUT) carries tenantId and omits an unset group_sync_inbound. Update (PATCH) leaves tenantId out and
// sends groupSyncInbound as null when the block is removed, because PATCH merges and would otherwise keep the old value.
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

	if data.UserSyncInbound != nil {
		userSyncInbound := graphmodels.NewCrossTenantUserSyncInbound()
		convert.FrameworkToGraphBool(data.UserSyncInbound.IsSyncAllowed, userSyncInbound.SetIsSyncAllowed)
		requestBody.SetUserSyncInbound(userSyncInbound)
	}

	switch {
	case data.GroupSyncInbound != nil:
		groupSyncInbound := graphmodels.NewCrossTenantGroupSyncInbound()
		convert.FrameworkToGraphBool(data.GroupSyncInbound.IsSyncAllowed, groupSyncInbound.SetIsSyncAllowed)
		requestBody.SetGroupSyncInbound(groupSyncInbound)
	case !isCreate:
		requestBody.SetAdditionalData(map[string]any{"groupSyncInbound": nil})
	}

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{"error": err.Error()})
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished constructing %s resource", ResourceName))

	return requestBody, nil
}
