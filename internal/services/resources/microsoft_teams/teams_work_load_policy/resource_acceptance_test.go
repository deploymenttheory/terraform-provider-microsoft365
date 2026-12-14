package teamsAdminAPIMicrosoftTeamsTeamsWorkLoadPolicy_test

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
	teamsworkloadpolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_work_load_policy"
)

var (
	testResource          = teamsworkloadpolicy.TeamsWorkLoadPolicyTestResource{}
	policyIdentityPattern = regexp.MustCompile("^Tag:acc-test-")
)

func loadAcceptanceTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/" + filename)
	if err != nil {
		panic("failed to load acceptance test configuration " + filename + ": " + err.Error())
	}
	return acceptance.ConfiguredM365ProviderBlock(config)
}

func TestAccResourceTeamsWorkLoadPolicy_01_MinimalToMaximalToMinimal(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {Source: "hashicorp/random", VersionConstraint: constants.ExternalProviderRandomVersion},
		},
		CheckDestroy: destroy.CheckDestroyedAllFunc(testResource, resourceType, 0),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating a minimal Teams workload policy") },
				Config:    loadAcceptanceTestTerraform("resource_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),
					check.That(resourceType+".test").Key("allow_calling").Exists(),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Updating the Teams workload policy to maximal in place")
				},
				Config: loadAcceptanceTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),

					check.That(resourceType+".test").Key("description").HasValue("Terraform workload policy"),
					check.That(resourceType+".test").Key("allow_calling").HasValue("false"),
					check.That(resourceType+".test").Key("allow_calling_pinned").HasValue("false"),
					check.That(resourceType+".test").Key("allow_meeting").HasValue("false"),
					check.That(resourceType+".test").Key("allow_meeting_pinned").HasValue("false"),
					check.That(resourceType+".test").Key("allow_messaging").HasValue("false"),
					check.That(resourceType+".test").Key("allow_messaging_pinned").HasValue("false"),
					check.That(resourceType+".test").Key("timeouts.read").HasValue("45s"),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Returning the Teams workload policy to minimal in place")
				},
				Config: loadAcceptanceTestTerraform("resource_minimal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),

					check.That(resourceType+".test").Key("description").HasValue("Terraform workload policy"),
					check.That(resourceType+".test").Key("allow_calling").HasValue("false"),
					check.That(resourceType+".test").Key("allow_calling_pinned").HasValue("false"),
					check.That(resourceType+".test").Key("allow_meeting").HasValue("false"),
					check.That(resourceType+".test").Key("allow_meeting_pinned").HasValue("false"),
					check.That(resourceType+".test").Key("allow_messaging").HasValue("false"),
					check.That(resourceType+".test").Key("allow_messaging_pinned").HasValue("false"),
					check.That(resourceType+".test").Key("timeouts.read").DoesNotExist(),
				),
			},
			{
				PreConfig:               func() { testlog.StepAction(resourceType, "Importing the Teams workload policy") },
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}
