package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	teamsnotificationandfeedspolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_notification_and_feeds_policy"
	policymocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_notification_and_feeds_policy/mocks"
)

const resourceType = teamsnotificationandfeedspolicy.ResourceName

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test configuration " + filename + ": " + err.Error())
	}
	return config
}

func TestUnitResourceTeamsNotificationAndFeedsPolicy_01_MinimalToMaximalToMinimal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsNotificationAndFeedsPolicyMock{}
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
					check.That(resourceType+".test").Key("suggested_feeds_enabled_type").Exists(),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),

					check.That(resourceType+".test").Key("description").HasValue("Terraform notification and feeds policy"),
					check.That(resourceType+".test").Key("suggested_feeds_enabled_type").HasValue("EnabledUserOverride"),
					check.That(resourceType+".test").Key("trending_feeds_enabled_type").HasValue("EnabledUserOverride"),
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

					check.That(resourceType+".test").Key("description").HasValue("Terraform notification and feeds policy"),
					check.That(resourceType+".test").Key("suggested_feeds_enabled_type").HasValue("EnabledUserOverride"),
					check.That(resourceType+".test").Key("trending_feeds_enabled_type").HasValue("EnabledUserOverride"),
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

func TestUnitResourceTeamsNotificationAndFeedsPolicy_02_ForbiddenCreate(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsNotificationAndFeedsPolicyMock{}
	policyMock.RegisterErrorMocks()
	defer httpmock.DeactivateAndReset()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_minimal.tf"),
				ExpectError: regexp.MustCompile("Error creating Teams notification and feeds policy"),
			},
		},
	})
}

func TestUnitResourceTeamsNotificationAndFeedsPolicy_03_InvalidMode(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_invalid_mode.tf"),
				ExpectError: regexp.MustCompile("value must be one of"),
			},
		},
	})
}
