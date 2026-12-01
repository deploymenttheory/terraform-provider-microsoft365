package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/exists"
)

// CrossTenantAccessPartnerSyncSettingsTestResource implements the types.TestResource interface for partner identity synchronization policies.
type CrossTenantAccessPartnerSyncSettingsTestResource struct{}

// Exists checks whether the identity synchronization policy for the partner tenant exists in Microsoft Graph.
func (r CrossTenantAccessPartnerSyncSettingsTestResource) Exists(ctx context.Context, _ any, state *terraform.InstanceState) (*bool, error) {
	//nolint:wrapcheck // Direct pass-through to generic helper with contextual errors
	return exists.CheckResourceExists(ctx, state, func(client *msgraphbetasdk.GraphServiceClient, ctx context.Context, state *terraform.InstanceState) error {
		partner := client.Policies().CrossTenantAccessPolicy().Partners().ByCrossTenantAccessPolicyConfigurationPartnerTenantId(state.Attributes["tenant_id"])
		_, err := partner.IdentitySynchronization().Get(ctx, nil)
		return err
	})
}
