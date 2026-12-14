package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/testlog"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	teamsnotificationandfeedspolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_notification_and_feeds_policy"
)

var (
	testResource          = teamsnotificationandfeedspolicy.TeamsNotificationAndFeedsPolicyTestResource{}
	policyIdentityPattern = regexp.MustCompile("^Tag:acc-test-")
)

func loadAcceptanceTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/" + filename)
	if err != nil {
		panic("failed to load acceptance test configuration " + filename + ": " + err.Error())
	}
	return acceptance.ConfiguredM365ProviderBlock(config)
}

func TestAccResourceTeamsNotificationAndFeedsPolicy_01_MinimalToMaximalToMinimal(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {Source: "hashicorp/random", VersionConstraint: constants.ExternalProviderRandomVersion},
		},
		CheckDestroy: destroy.CheckDestroyedAllFunc(testResource, resourceType, 0),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating a minimal Teams notification and feeds policy") },
				Config:    loadAcceptanceTestTerraform("resource_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),
					check.That(resourceType+".test").Key("suggested_feeds_enabled_type").Exists(),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Updating the Teams notification and feeds policy to maximal in place")
				},
				Config: loadAcceptanceTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),

					check.That(resourceType+".test").Key("description").HasValue("Terraform notification and feeds policy"),
					check.That(resourceType+".test").Key("suggested_feeds_enabled_type").HasValue("EnabledUserOverride"),
					check.That(resourceType+".test").Key("trending_feeds_enabled_type").HasValue("EnabledUserOverride"),
					check.That(resourceType+".test").Key("timeouts.read").HasValue("45s"),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Returning the Teams notification and feeds policy to minimal in place")
				},
				Config: loadAcceptanceTestTerraform("resource_minimal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),

					check.That(resourceType+".test").Key("description").HasValue("Terraform notification and feeds policy"),
					check.That(resourceType+".test").Key("suggested_feeds_enabled_type").HasValue("EnabledUserOverride"),
					check.That(resourceType+".test").Key("trending_feeds_enabled_type").HasValue("EnabledUserOverride"),
					check.That(resourceType+".test").Key("timeouts.read").DoesNotExist(),
				),
			},
			{
				PreConfig:               func() { testlog.StepAction(resourceType, "Importing the Teams notification and feeds policy") },
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}
