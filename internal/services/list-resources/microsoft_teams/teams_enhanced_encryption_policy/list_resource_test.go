package teamsAdminAPIMicrosoftTeamsTeamsEnhancedEncryptionPolicy_test

import (
	"net/http"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/querycheck"
	"github.com/hashicorp/terraform-plugin-testing/querycheck/queryfilter"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/jarcoal/httpmock"
)

const listAddress = "microsoft365_teams_admin_api_microsoft_teams_teams_enhanced_encryption_policy.all"

func TestUnitListResourceTeamsEnhancedEncryptionPolicy_01_All(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	t.Cleanup(httpmock.DeactivateAndReset)
	mocks.NewMocks().AuthMocks.RegisterMocks()
	mocks.RegisterTeamsAdminServiceDiscovery()

	body, err := helpers.ParseJSONFile("tests/responses/get_teams_policies.json")
	if err != nil {
		t.Fatal(err)
	}
	httpmock.RegisterResponder(http.MethodGet,
		"https://api.interfaces.records.teams.microsoft.com/Skype.Policy/configurations/TeamsEnhancedEncryptionPolicy",
		httpmock.NewStringResponder(http.StatusOK, body))

	query, err := helpers.ParseHCLFile("tests/terraform/unit/list_resource_01_all.tfquery.hcl")
	if err != nil {
		t.Fatal(err)
	}
	identity := map[string]knownvalue.Check{"id": knownvalue.StringExact("Tag:fixture-policy")}
	match := queryfilter.ByResourceIdentity(identity)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_14_0),
		},
		Steps: []resource.TestStep{
			{
				Query:  true,
				Config: query,
				QueryResultChecks: []querycheck.QueryResultCheck{
					querycheck.ExpectLength(listAddress, 1),
					querycheck.ExpectIdentity(listAddress, identity),
					querycheck.ExpectResourceDisplayName(listAddress, match, knownvalue.StringExact("fixture-policy")),
					querycheck.ExpectResourceKnownValues(listAddress, match, []querycheck.KnownValueCheck{
						{Path: tfjsonpath.New("description"), KnownValue: knownvalue.StringExact("Terraform enhanced encryption policy")},
					}),
				},
			},
		},
	})
}
