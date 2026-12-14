package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy_test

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
	teamsmessagingpolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_messaging_policy"
)

var (
	testResource          = teamsmessagingpolicy.TeamsMessagingPolicyTestResource{}
	policyIdentityPattern = regexp.MustCompile("^Tag:acc-test-")
)

func loadAcceptanceTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/" + filename)
	if err != nil {
		panic("failed to load acceptance test configuration " + filename + ": " + err.Error())
	}
	return acceptance.ConfiguredM365ProviderBlock(config)
}

func TestAccResourceTeamsMessagingPolicy_01_Lifecycle(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {Source: "hashicorp/random", VersionConstraint: constants.ExternalProviderRandomVersion},
		},
		CheckDestroy: destroy.CheckDestroyedAllFunc(testResource, resourceType, 0),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating a custom Teams messaging policy") },
				Config:    loadAcceptanceTestTerraform("resource_lifecycle-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("id").MatchesRegex(policyIdentityPattern),
					check.That(resourceType+".test").Key("description").HasValue("Initial SDK messaging policy"),
					check.That(resourceType+".test").Key("allow_giphy").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_edit_message").HasValue("false"),
				),
			},
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Updating the custom Teams messaging policy") },
				Config:    loadAcceptanceTestTerraform("resource_lifecycle-update.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("description").HasValue("Updated SDK messaging policy"),
					check.That(resourceType+".test").Key("allow_giphy").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_edit_message").HasValue("true"),
				),
			},
			{
				PreConfig:               func() { testlog.StepAction(resourceType, "Importing the custom Teams messaging policy") },
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}
