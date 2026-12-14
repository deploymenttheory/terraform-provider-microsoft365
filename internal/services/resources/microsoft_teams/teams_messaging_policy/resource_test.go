package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	teamsmessagingpolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_messaging_policy"
	policymocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_messaging_policy/mocks"
)

const resourceType = teamsmessagingpolicy.ResourceName

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test configuration " + filename + ": " + err.Error())
	}
	return config
}

func TestUnitResourceTeamsMessagingPolicy_01_Lifecycle(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsMessagingPolicyMock{}
	policyMock.RegisterMocks()
	capture := mocks.CaptureTeamsRequests(t)
	defer httpmock.DeactivateAndReset()
	defer policyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_lifecycle-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("description").HasValue("Initial SDK messaging policy"),
					check.That(resourceType+".test").Key("allow_giphy").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_edit_message").HasValue("false"),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_lifecycle-update.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("description").HasValue("Updated SDK messaging policy"),
					check.That(resourceType+".test").Key("allow_giphy").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_edit_message").HasValue("true"),
					check.That(resourceType+".test").Key("timeouts.read").HasValue("45s"),
				),
			},
			{
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})

	capture.AssertMatchesFixture(t, "tests/requests/01_lifecycle.json")
}

func TestUnitResourceTeamsMessagingPolicy_02_ForbiddenCreate(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsMessagingPolicyMock{}
	policyMock.RegisterErrorMocks()
	defer httpmock.DeactivateAndReset()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_lifecycle-create.tf"),
				ExpectError: regexp.MustCompile("Error creating Teams messaging policy"),
			},
		},
	})
}
