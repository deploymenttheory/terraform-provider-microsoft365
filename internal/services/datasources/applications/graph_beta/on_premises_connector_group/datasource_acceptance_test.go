package graphBetaApplicationsOnPremisesConnectorGroup_test

import (
	"regexp"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDatasourceOnPremisesConnectorGroup_01_Default(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: loadConfig(t, "acceptance/default.tf"),
			Check: resource.ComposeTestCheckFunc(
				check.That(dataSourceAddress).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]{36}$`)),
				check.That(dataSourceAddress).Key("name").Exists(),
				check.That(dataSourceAddress).Key("is_default").HasValue("true"),
				check.That(dataSourceAddress).Key("connector_group_type").HasValue("applicationProxy"),
			),
		}},
	})
}
