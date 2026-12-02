package graphBetaNetworkSecureEnterpriseBrowser_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	target "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_secure_enterprise_browser"
	testmocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_secure_enterprise_browser/mocks"
)

const resourceType = target.ResourceName

func TestUnitResourceNetworkSecureEnterpriseBrowser_01_Lifecycle(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	m := &testmocks.Mock{}
	m.RegisterMocks()
	t.Cleanup(func() { httpmock.DeactivateAndReset(); m.CleanupMockState() })
	capture := mocks.CaptureGraphRequests(t)
	initial, err := helpers.ParseHCLFile("tests/terraform/unit/resource.tf")
	require.NoError(t, err)
	updated, err := helpers.ParseHCLFile("tests/terraform/unit/resource_updated.tf")
	require.NoError(t, err)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: initial,
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("secureEnterpriseBrowserConfig"),
					check.That(resourceType+".test").Key("internet_access.is_enabled").HasValue("true"),
					check.That(resourceType+".test").Key("private_access.is_enabled").HasValue("false"),
				),
			},
			{
				ResourceName:      resourceType + ".test",
				ImportState:       true,
				ImportStateId:     "secureEnterpriseBrowserConfig",
				ImportStateVerify: true,
			},
			{Config: initial, PlanOnly: true},
			{
				Config: updated,
				Check:  check.That(resourceType + ".test").Key("private_access.is_enabled").HasValue("true"),
			},
			{Config: updated, PlanOnly: true},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/lifecycle.json")
	require.Equal(t, []map[string]any{
		{"internetAccess": map[string]any{"isEnabled": true}, "privateAccess": map[string]any{"isEnabled": false}},
		{"privateAccess": map[string]any{"isEnabled": true}},
	}, m.Patches)
}
