package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform maps the remote CrossTenantIdentitySyncPolicyPartner to Terraform state.
// A null userSyncInbound or groupSyncInbound maps to a null block.
func MapRemoteStateToTerraform(ctx context.Context, data *CrossTenantAccessPartnerSyncSettingsResourceModel, remoteResource graphmodels.CrossTenantIdentitySyncPolicyPartnerable) {
	if remoteResource == nil {
		tflog.Debug(ctx, "Remote resource is nil")
		return
	}

	tenantID := convert.GraphToFrameworkString(remoteResource.GetTenantId())
	tflog.Debug(ctx, "Starting to map remote state to Terraform state", map[string]any{"resourceId": tenantID.ValueString()})

	data.ID = tenantID
	data.TenantID = tenantID
	data.DisplayName = convert.GraphToFrameworkString(remoteResource.GetDisplayName())

	data.UserSyncInbound = nil
	if userSyncInbound := remoteResource.GetUserSyncInbound(); userSyncInbound != nil {
		data.UserSyncInbound = &CrossTenantUserSyncInboundModel{IsSyncAllowed: convert.GraphToFrameworkBool(userSyncInbound.GetIsSyncAllowed())}
	}

	data.GroupSyncInbound = nil
	if groupSyncInbound := remoteResource.GetGroupSyncInbound(); groupSyncInbound != nil {
		data.GroupSyncInbound = &CrossTenantGroupSyncInboundModel{IsSyncAllowed: convert.GraphToFrameworkBool(groupSyncInbound.GetIsSyncAllowed())}
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished mapping resource %s with id %s", ResourceName, data.ID.ValueString()))
}
