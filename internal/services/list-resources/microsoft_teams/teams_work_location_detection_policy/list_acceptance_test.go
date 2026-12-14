package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy_test

import (
	"fmt"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccListResourceTeamsWorkLocationDetectionPolicy_01_QueryAndImport(t *testing.T) {
	name := "acc-test-teams-work-location-detection-list-" + uuid.NewString()
	address := "microsoft365_teams_admin_api_microsoft_teams_teams_work_location_detection_policy.test"
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/resource_minimal.tf")
	if err != nil {
		t.Fatal(err)
	}
	query, err := helpers.ParseHCLFile("tests/terraform/acceptance/list_resource_01_all.tfquery.hcl")
	if err != nil {
		t.Fatal(err)
	}
	id := "Tag:" + name
	identity := map[string]knownvalue.Check{"id": knownvalue.StringExact(id)}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(config, name),
				Check:  resource.TestCheckResourceAttr(address, "id", id),
			},
			{
				Query:  true,
				Config: query,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectIdentity(listAddress, identity),
					querycheck.ExpectResourceDisplayName(listAddress, queryfilter.ByResourceIdentity(identity), knownvalue.StringExact(name)),
				},
			},
			{
				ResourceName:    address,
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithResourceIdentity,
			},
		},
	})
}
