package teamsAdminAPIMicrosoftTeamsTeamsShiftsPolicy_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	teamsshiftspolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_shifts_policy"
	policymocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_shifts_policy/mocks"
)

const resourceType = teamsshiftspolicy.ResourceName

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test configuration " + filename + ": " + err.Error())
	}
	return config
}

func TestUnitResourceTeamsShiftsPolicy_01_MinimalToMaximalToMinimal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsShiftsPolicyMock{}
	policyMock.RegisterMocks()
	capture := mocks.CaptureTeamsRequests(t)
	defer httpmock.DeactivateAndReset()
	defer policyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("access_grace_period_minutes").Exists(),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("shift_notice_frequency").HasValue("Always"),
					check.That(resourceType+".test").Key("shift_notice_message_type").HasValue("CustomMessage"),
					check.That(resourceType+".test").Key("shift_notice_message_custom").HasValue("Your next shift will begin shortly."),
					check.That(resourceType+".test").Key("access_type").HasValue("UnrestrictedAccess_TeamsApp"),
					check.That(resourceType+".test").Key("access_grace_period_minutes").HasValue("10"),
					check.That(resourceType+".test").Key("enable_schedule_owner_permissions").HasValue("true"),
					check.That(resourceType+".test").Key("timeouts.read").HasValue("45s"),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("shift_notice_frequency").HasValue("Always"),
					check.That(resourceType+".test").Key("shift_notice_message_custom").HasValue("Your next shift will begin shortly."),
					check.That(resourceType+".test").Key("access_grace_period_minutes").HasValue("10"),
					check.That(resourceType+".test").Key("timeouts.read").DoesNotExist(),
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

	capture.AssertMatchesFixture(t, "tests/requests/01_minimal_to_maximal_to_minimal.json")
}

func TestUnitResourceTeamsShiftsPolicy_02_ForbiddenCreate(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsShiftsPolicyMock{}
	policyMock.RegisterErrorMocks()
	defer httpmock.DeactivateAndReset()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_minimal.tf"),
				ExpectError: regexp.MustCompile("Error creating Teams Shifts policy"),
			},
		},
	})
}

func TestUnitResourceTeamsShiftsPolicy_03_InvalidName(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_invalid_name.tf"),
				ExpectError: regexp.MustCompile("Invalid Teams policy name"),
			},
		},
	})
}
