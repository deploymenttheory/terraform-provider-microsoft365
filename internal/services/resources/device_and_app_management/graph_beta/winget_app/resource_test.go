package graphBetaWinGetApp_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	wingetmocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/device_and_app_management/graph_beta/winget_app/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"
)

func runWinGetAppUnit(t *testing.T, steps []resource.TestStep) {
	t.Helper()

	create, err := os.ReadFile("tests/responses/validate_create/post_winget_app.json")
	require.NoError(t, err)
	var defaults map[string]any
	require.NoError(t, json.Unmarshal(create, &defaults))

	repositoryError, err := os.ReadFile("tests/responses/validate_error/patch_repository_type.json")
	require.NoError(t, err)

	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	t.Cleanup(httpmock.DeactivateAndReset)
	mocks.NewMocks().AuthMocks.RegisterMocks()
	var appMock wingetmocks.WinGetAppMock
	appMock.RegisterMocks(defaults, string(repositoryError))
	registerStoreMocks(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func TestUnitResourceWinGetApp_01_ManualLifecycle(t *testing.T) {
	runWinGetAppUnit(t, manualLifecycleSteps(t, "unit"))
}

func TestUnitResourceWinGetApp_02_ExplicitIcon(t *testing.T) {
	runWinGetAppUnit(t, iconSteps(t, "unit"))
}

func TestUnitResourceWinGetApp_03_Import(t *testing.T) {
	runWinGetAppUnit(t, importSteps(t, "unit", func(string) {}))
}

func registerStoreMocks(t *testing.T) {
	t.Helper()

	page, err := os.ReadFile("tests/responses/store/product_page.html")
	require.NoError(t, err)
	manifest, err := os.ReadFile("tests/responses/store/package_manifest.json")
	require.NoError(t, err)
	icon, err := base64.StdEncoding.DecodeString(fixtureIcon)
	require.NoError(t, err)

	httpmock.RegisterResponder(http.MethodGet, "https://apps.microsoft.com/detail/9nzvdkpmr9rd?hl=en-gb&gl=GB",
		httpmock.NewBytesResponder(http.StatusOK, page))
	httpmock.RegisterResponder(http.MethodGet, "https://storeedgefd.dsx.mp.microsoft.com/v9.0/packageManifests/9NZVDKPMR9RD",
		httpmock.NewBytesResponder(http.StatusOK, manifest))
	httpmock.RegisterResponder(http.MethodGet, "https://store-images.s-microsoft.com/image/apps/winget-test-icon",
		httpmock.NewBytesResponder(http.StatusOK, icon))
}

func TestUnitResourceWinGetApp_04_StoreMetadata(t *testing.T) {
	runWinGetAppUnit(t, storeMetadataSteps(t, "unit"))
}

func TestUnitResourceWinGetApp_05_StoreMetadataWithDisplayName(t *testing.T) {
	runWinGetAppUnit(t, storeMetadataOverrideSteps(t, "unit"))
}
