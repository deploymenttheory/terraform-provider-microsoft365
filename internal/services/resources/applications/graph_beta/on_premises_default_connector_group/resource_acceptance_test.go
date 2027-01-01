package graphBetaApplicationsOnPremisesDefaultConnectorGroup_test

import (
	"regexp"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/testlog"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaApplicationsOnPremisesDefaultConnectorGroup "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/applications/graph_beta/on_premises_default_connector_group"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResourceDefaultConnectorGroup_01_Adopt(t *testing.T) {
	resourceType := graphBetaApplicationsOnPremisesDefaultConnectorGroup.ResourceName
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/resource.tf")
	if err != nil {
		t.Fatalf("failed to load acceptance config: %v", err)
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			PreConfig: func() { testlog.StepAction(resourceType, "Adopting the default connector group without changes") },
			Config:    config,
			Check: resource.ComposeTestCheckFunc(
				resource.TestMatchResourceAttr(resourceType+".test", "id", regexp.MustCompile(`^[0-9a-f-]{36}$`)),
				resource.TestCheckResourceAttrSet(resourceType+".test", "name"),
				resource.TestCheckResourceAttrSet(resourceType+".test", "region"),
			),
		}},
	})
}
