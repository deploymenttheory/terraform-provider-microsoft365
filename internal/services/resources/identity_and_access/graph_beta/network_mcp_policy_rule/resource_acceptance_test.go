package graphBetaNetworkMCPPolicyRule_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	target "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_mcp_policy_rule"
)

func TestAccResourceNetworkMCPPolicyRule_01_Lifecycle(t *testing.T) {
	testResource := target.NetworkMCPPolicyRuleTestResource{}
	config := func(file string) string {
		v, e := helpers.ParseHCLFile("tests/terraform/acceptance/" + file)
		if e != nil {
			t.Fatal(e)
		}
		return acceptance.ConfiguredM365ProviderBlock(v)
	}
	var savedID string
	sameID := func(s *terraform.State) error {
		id := s.RootModule().Resources[resourceType+".test"].Primary.ID
		if savedID == "" {
			savedID = id
			t.Logf("Created MCP rule %s/%s", s.RootModule().Resources[resourceType+".test"].Primary.Attributes["mcp_policy_id"], id)
		} else if id != savedID {
			return fmt.Errorf("in-place update replaced resource: %s -> %s", savedID, id)
		}
		return nil
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		CheckDestroy: destroy.CheckDestroyedAllFunc(testResource, resourceType, 0),
		Steps: []resource.TestStep{
			{
				Config: config("resource.tf"),
				Check: resource.ComposeTestCheckFunc(
					sameID,
					check.That(resourceType+".test").ExistsInGraph(testResource),
				),
			},
			{
				ResourceName:      resourceType + ".test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					v := s.RootModule().Resources[resourceType+".test"]
					return v.Primary.Attributes["mcp_policy_id"] + "/" + v.Primary.ID, nil
				},
			},
			{
				Config: config("resource_updated.tf"),
				Check: resource.ComposeTestCheckFunc(
					sameID,
					check.That(resourceType+".test").Key("enabled").HasValue("false"),
					check.That(resourceType+".test").Key("status").HasValue("disabled"),
					check.That(resourceType+".test").Key("priority").HasValue("65001"),
					check.That(resourceType+".test").ExistsInGraph(testResource),
					check.That(resourceType+".test").Key("description").DoesNotExist(),
				),
			},
			{
				Config: config("resource_empty_description.tf"),
				Check: resource.ComposeTestCheckFunc(
					sameID,
					check.That(resourceType+".test").Key("description").HasValue(""),
				),
			},
			{
				Config: config("resource_no_conditions.tf"),
				Check: resource.ComposeTestCheckFunc(
					sameID,
					check.That(resourceType+".test").Key("enabled").HasValue("false"),
					check.That(resourceType+".test").Key("status").HasValue("disabled"),
					check.That(resourceType+".test").Key("matching_conditions").DoesNotExist(),
				),
			},
		},
	})
}
