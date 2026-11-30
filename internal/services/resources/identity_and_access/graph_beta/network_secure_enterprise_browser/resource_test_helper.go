package graphBetaNetworkSecureEnterpriseBrowser

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/exists"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
)

type NetworkSecureEnterpriseBrowserTestResource struct{}

func (r NetworkSecureEnterpriseBrowserTestResource) Exists(ctx context.Context, _ any, state *terraform.InstanceState) (*bool, error) {
	//nolint:wrapcheck // The shared existence helper supplies operation context.
	return exists.CheckResourceExists(ctx, state, func(client *msgraphbetasdk.GraphServiceClient, ctx context.Context, _ *terraform.InstanceState) error {
		r := NewNetworkSecureEnterpriseBrowserResource().(*NetworkSecureEnterpriseBrowserResource)
		getConfig := customrequests.GetRequestConfig{Endpoint: r.ResourcePath, ResourceIDPattern: customrequests.ResourceIDPatternNone}
		if _, err := customrequests.GetRequestByResourceId(ctx, client.GetAdapter(), getConfig); err != nil {
			return fmt.Errorf("get secure enterprise browser config: %w", err)
		}
		return nil
	})
}
