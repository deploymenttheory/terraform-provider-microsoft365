package graphBetaNetworkSecureEnterpriseBrowser_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
	target "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_secure_enterprise_browser"
)

const endpoint = "/networkAccess/secureEnterpriseBrowserConfig"

type remoteSettings struct {
	InternetAccess struct {
		IsEnabled *bool `json:"isEnabled"`
	} `json:"internetAccess"`
	PrivateAccess struct {
		IsEnabled *bool `json:"isEnabled"`
	} `json:"privateAccess"`
}

func getRemoteSettings(ctx context.Context, client *msgraphbetasdk.GraphServiceClient) (internet, private bool, err error) {
	var remote remoteSettings
	if _, err := customrequests.GetRequestByResourceId(ctx, client.GetAdapter(), customrequests.GetRequestConfig{Endpoint: endpoint, RawResponse: &remote}); err != nil {
		return false, false, fmt.Errorf("get Microsoft Edge settings: %w", err)
	}
	if remote.InternetAccess.IsEnabled == nil || remote.PrivateAccess.IsEnabled == nil {
		return false, false, fmt.Errorf("graph omitted a Microsoft Edge setting: %+v", remote)
	}
	return *remote.InternetAccess.IsEnabled, *remote.PrivateAccess.IsEnabled, nil
}

// waitForRemoteSettings polls Graph until both settings match, allowing for replica lag.
func waitForRemoteSettings(client *msgraphbetasdk.GraphServiceClient, internet, private bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for {
		gotInternet, gotPrivate, err := getRemoteSettings(ctx, client)
		if err == nil && gotInternet == internet && gotPrivate == private {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("graph has internetAccess=%t privateAccess=%t (err %v), want %t and %t", gotInternet, gotPrivate, err, internet, private)
		case <-time.After(5 * time.Second):
		}
	}
}

func checkRemoteSettings(client *msgraphbetasdk.GraphServiceClient, internet, private bool) resource.TestCheckFunc {
	return func(*terraform.State) error { return waitForRemoteSettings(client, internet, private) }
}

// TestAccResourceNetworkSecureEnterpriseBrowser_01_Lifecycle changes one setting and checks that Graph keeps the
// other, that destroy leaves the settings in place, and that cleanup restores the original values. Run it only in a
// dedicated test tenant: it changes the tenant's Microsoft Edge traffic forwarding while it runs.
func TestAccResourceNetworkSecureEnterpriseBrowser_01_Lifecycle(t *testing.T) {
	mocks.TestAccPreCheck(t)
	client, err := acceptance.TestGraphClient()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	internet, private, err := getRemoteSettings(ctx, client)
	require.NoError(t, err)
	t.Cleanup(func() {
		restoreCtx, restoreCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer restoreCancel()
		restore := map[string]any{
			"internetAccess": map[string]any{"isEnabled": internet},
			"privateAccess":  map[string]any{"isEnabled": private},
		}
		require.NoError(t, customrequests.PatchRequestByResourceId(restoreCtx, client.GetAdapter(), customrequests.PatchRequestConfig{Endpoint: endpoint, RawBody: restore}))
		require.NoError(t, waitForRemoteSettings(client, internet, private), "cleanup must restore the original settings")
	})

	hcl, err := helpers.ParseHCLFile("tests/terraform/acceptance/resource.tf")
	require.NoError(t, err)
	cfg := acceptance.ConfiguredM365ProviderBlock(hcl)
	original := config.Variables{"internet_access_enabled": config.BoolVariable(internet), "private_access_enabled": config.BoolVariable(private)}
	changed := config.Variables{"internet_access_enabled": config.BoolVariable(!internet), "private_access_enabled": config.BoolVariable(private)}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {Source: "hashicorp/random", VersionConstraint: constants.ExternalProviderRandomVersion},
		},
		// The singleton has no delete API: destroy must leave the last applied settings in Graph.
		CheckDestroy: checkRemoteSettings(client, !internet, private),
		Steps: []resource.TestStep{
			{
				Config:          cfg,
				ConfigVariables: original,
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(target.NetworkSecureEnterpriseBrowserTestResource{}),
					checkSettings(fmt.Sprint(internet), fmt.Sprint(private)),
					checkRemoteSettings(client, internet, private),
				),
			},
			{
				Config:          cfg,
				ConfigVariables: changed,
				Check: resource.ComposeTestCheckFunc(
					checkSettings(fmt.Sprint(!internet), fmt.Sprint(private)),
					checkRemoteSettings(client, !internet, private),
				),
			},
			{Config: cfg, ConfigVariables: changed, PlanOnly: true},
			{
				Config:                  cfg,
				ConfigVariables:         changed,
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateId:           singletonID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}
