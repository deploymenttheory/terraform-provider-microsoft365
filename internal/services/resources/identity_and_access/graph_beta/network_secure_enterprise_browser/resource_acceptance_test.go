package graphBetaNetworkSecureEnterpriseBrowser_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	customrequests "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/custom_requests"
	target "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_secure_enterprise_browser"
)

const endpoint = "/networkAccess/secureEnterpriseBrowserConfig"

// TestAccResourceNetworkSecureEnterpriseBrowser_01_Lifecycle adopts the current tenant settings and restores them afterwards.
func TestAccResourceNetworkSecureEnterpriseBrowser_01_Lifecycle(t *testing.T) {
	if os.Getenv("TF_ACC") != "1" {
		t.Skip("TF_ACC=1 and approved tenant required")
	}
	mocks.TestAccPreCheck(t)
	client, err := acceptance.TestGraphClient()
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	var original struct {
		InternetAccess struct {
			IsEnabled *bool `json:"isEnabled"`
		} `json:"internetAccess"`
		PrivateAccess struct {
			IsEnabled *bool `json:"isEnabled"`
		} `json:"privateAccess"`
	}
	_, err = customrequests.GetRequestByResourceId(ctx, client.GetAdapter(), customrequests.GetRequestConfig{Endpoint: endpoint, RawResponse: &original})
	require.NoError(t, err)
	require.NotNil(t, original.InternetAccess.IsEnabled)
	require.NotNil(t, original.PrivateAccess.IsEnabled)
	internet, private := *original.InternetAccess.IsEnabled, *original.PrivateAccess.IsEnabled
	t.Cleanup(func() {
		restoreCtx, restoreCancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer restoreCancel()
		restore := map[string]any{
			"internetAccess": map[string]any{"isEnabled": internet},
			"privateAccess":  map[string]any{"isEnabled": private},
		}
		require.NoError(t, customrequests.PatchRequestByResourceId(restoreCtx, client.GetAdapter(), customrequests.PatchRequestConfig{Endpoint: endpoint, RawBody: restore}))
	})

	source, err := helpers.ParseHCLFile("tests/terraform/acceptance/resource.tf")
	require.NoError(t, err)
	source = fmt.Sprintf("variable \"internet_access_enabled\" { default = %t }\nvariable \"private_access_enabled\" { default = %t }\n",
		internet, private) + source
	config := acceptance.ConfiguredM365ProviderBlock(source)
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check:  check.That(resourceType + ".test").ExistsInGraph(target.NetworkSecureEnterpriseBrowserTestResource{}),
			},
			{
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateId:           "secureEnterpriseBrowserConfig",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{Config: config, PlanOnly: true},
		},
	})
}
