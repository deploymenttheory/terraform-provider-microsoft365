package graphBetaApplicationsOnPremisesConnectorGroup_test

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaApplicationsOnPremisesConnectorGroup "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/datasources/applications/graph_beta/on_premises_connector_group"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"
)

const (
	dataSourceAddress  = "data." + graphBetaApplicationsOnPremisesConnectorGroup.DataSourceName + ".test"
	connectorGroupsURL = "https://graph.microsoft.com/beta/onPremisesPublishingProfiles/applicationProxy/connectorGroups"
	connectorGroupID   = "11111111-1111-1111-1111-111111111111"
	defaultGroupID     = "22222222-2222-2222-2222-222222222222"
)

func loadConfig(t *testing.T, filename string) string {
	t.Helper()
	config, err := helpers.ParseHCLFile("tests/terraform/" + filename)
	if err != nil {
		t.Fatalf("failed to load config %s: %v", filename, err)
	}
	return config
}

func setupMocks(t *testing.T) *mocks.RequestCapture {
	t.Helper()
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	t.Cleanup(httpmock.DeactivateAndReset)

	mocks.NewMocks().AuthMocks.RegisterMocks()
	for url, fixture := range map[string]string{
		connectorGroupsURL:                          "list_connector_groups.json",
		connectorGroupsURL + "/" + connectorGroupID: "get_connector_group.json",
	} {
		response, err := helpers.ParseJSONFile("tests/responses/validate_get/" + fixture)
		if err != nil {
			t.Fatalf("failed to load response fixture %s: %v", fixture, err)
		}
		httpmock.RegisterResponder("GET", url,
			httpmock.NewStringResponder(200, response).HeaderSet(http.Header{"Content-Type": []string{"application/json"}}))
	}
	return mocks.CaptureGraphRequests(t)
}

func TestUnitDatasourceOnPremisesConnectorGroup_01_Lookups(t *testing.T) {
	tests := []struct {
		name, id, groupName, isDefault, region string
	}{
		{name: "by_id", id: connectorGroupID, groupName: "unit-test-connector-group", isDefault: "false", region: "nam"},
		{name: "by_name", id: connectorGroupID, groupName: "unit-test-connector-group", isDefault: "false", region: "nam"},
		{name: "default", id: defaultGroupID, groupName: "Default", isDefault: "true", region: "japan"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			capture := setupMocks(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config: loadConfig(t, "unit/"+tt.name+".tf"),
					Check: resource.ComposeTestCheckFunc(
						check.That(dataSourceAddress).Key("id").HasValue(tt.id),
						check.That(dataSourceAddress).Key("name").HasValue(tt.groupName),
						check.That(dataSourceAddress).Key("is_default").HasValue(tt.isDefault),
						check.That(dataSourceAddress).Key("region").HasValue(tt.region),
						check.That(dataSourceAddress).Key("connector_group_type").HasValue("applicationProxy"),
					),
				}},
			})
			capture.AssertMatchesFixture(t, "tests/requests/"+tt.name+".json")
		})
	}
}

func TestUnitDatasourceOnPremisesConnectorGroup_02_Errors(t *testing.T) {
	tests := []struct {
		name, expected string
	}{
		{name: "name_not_found", expected: `no connector group found`},
		{name: "name_duplicate", expected: `found 2 connector groups`},
		{name: "invalid_no_lookup", expected: `Invalid Attribute Combination`},
		{name: "invalid_multiple_lookups", expected: `Invalid Attribute Combination`},
		{name: "invalid_is_default_false", expected: `Invalid Attribute Value`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupMocks(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      loadConfig(t, "unit/"+tt.name+".tf"),
					ExpectError: regexp.MustCompile(tt.expected),
				}},
			})
		})
	}
}
