package graphBetaApplicationsOnPremisesPublishing_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaApplicationsOnPremisesPublishing "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/applications/graph_beta/application_on_premises_publishing"
	onPremisesPublishingMocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/applications/graph_beta/application_on_premises_publishing/mocks"
)

var resourceType = graphBetaApplicationsOnPremisesPublishing.ResourceName

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test config " + filename + ": " + err.Error())
	}
	return config
}

func setupMockEnvironment() *onPremisesPublishingMocks.OnPremisesPublishingMock {
	httpmock.Activate()
	mockClient := mocks.NewMocks()
	mockClient.AuthMocks.RegisterMocks()
	onPremisesPublishingMock := &onPremisesPublishingMocks.OnPremisesPublishingMock{}
	onPremisesPublishingMock.RegisterMocks()
	return onPremisesPublishingMock
}

// expectPatches checks the onPremisesPublishing object of each PATCH sent so far.
func expectPatches(mock *onPremisesPublishingMocks.OnPremisesPublishingMock, want ...map[string]any) resource.TestCheckFunc {
	return func(*terraform.State) error {
		got := mock.Patches()
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("PATCH bodies = %v, want %v", got, want)
		}
		return nil
	}
}

// TestUnitResourceOnPremisesPublishing_01_CreateUpdateImport creates the publishing settings with one PATCH of every
// configured value, then changes two of them: Update must PATCH only the changed values, and the import must match.
func TestUnitResourceOnPremisesPublishing_01_CreateUpdateImport(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	mock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer mock.CleanupMockState()

	created := map[string]any{
		"internalUrl":                "https://intranet.contoso.local/",
		"externalUrl":                "https://intranet-contoso.msappproxy.net/",
		"externalAuthenticationType": "aadPreAuthentication",
		"applicationServerTimeout":   "default",
		"isOnPremPublishingEnabled":  true,
		"isSecureCookieEnabled":      false,
	}
	updated := map[string]any{
		"applicationServerTimeout": "long",
		"isSecureCookieEnabled":    true,
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_01.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("application_id").HasValue(onPremisesPublishingMocks.ApplicationID),
					check.That(resourceType+".test").Key("application_server_timeout").HasValue("default"),
					check.That(resourceType+".test").Key("is_secure_cookie_enabled").HasValue("false"),
					expectPatches(mock, created),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_02_update.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("application_server_timeout").HasValue("long"),
					check.That(resourceType+".test").Key("is_secure_cookie_enabled").HasValue("true"),
					check.That(resourceType+".test").Key("internal_url").HasValue("https://intranet.contoso.local/"),
					expectPatches(mock, created, updated),
				),
			},
			{
				ResourceName:                         resourceType + ".test",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        onPremisesPublishingMocks.ApplicationID,
				ImportStateVerifyIdentifierAttribute: "application_id",
				ImportStateVerifyIgnore:              []string{"timeouts"},
			},
		},
	})
}
