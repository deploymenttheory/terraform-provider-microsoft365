package graphBetaConditionalAccessPolicy_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"
)

var cau021Resource = resourceType + ".cau021_private_access_sign_in_every_time"

// cau021WithTimeouts returns the CAU021 config, with an MFA grant control when withMFA is set, and a timeouts block
// with every key set to duration unless duration is empty.
func cau021WithTimeouts(withMFA bool, duration string) string {
	config := loadUnitTestTerraform("resource_cau021-selected.tf")
	if withMFA {
		config = cau021Config(`grant_controls = { operator = "OR", built_in_controls = ["mfa"] }`, "everyTimeStrict")
	}
	config = strings.TrimSpace(config)
	if duration == "" {
		return config + "\n"
	}
	return strings.TrimSuffix(config, "}") + fmt.Sprintf("\n  timeouts = {\n    create = %[1]q\n    read   = %[1]q\n    update = %[1]q\n    delete = %[1]q\n  }\n}\n", duration)
}

// TestUnitResourceConditionalAccessPolicy_52_TimeoutsLifecycle covers issue #4849: Update reads back from the prior
// state, so adding, changing or removing a timeouts block failed with "Provider produced inconsistent result after
// apply: .timeouts" until the planned timeouts were carried into the response state.
func TestUnitResourceConditionalAccessPolicy_52_TimeoutsLifecycle(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	expectUpdate := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(cau021Resource, plancheck.ResourceActionUpdate)}}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cau021WithTimeouts(false, ""),
				Check:  check.That(cau021Resource).Key("timeouts.update").DoesNotExist(),
			},
			{
				Config:           cau021WithTimeouts(false, "300s"),
				ConfigPlanChecks: expectUpdate,
				Check:            check.That(cau021Resource).Key("timeouts.update").HasValue("300s"),
			},
			{
				Config:           cau021WithTimeouts(false, "600s"),
				ConfigPlanChecks: expectUpdate,
				Check:            check.That(cau021Resource).Key("timeouts.update").HasValue("600s"),
			},
			{
				Config:           cau021WithTimeouts(true, "600s"),
				ConfigPlanChecks: expectUpdate,
				Check: resource.ComposeTestCheckFunc(
					check.That(cau021Resource).Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
					check.That(cau021Resource).Key("timeouts.update").HasValue("600s"),
				),
			},
			{
				Config:           cau021WithTimeouts(true, ""),
				ConfigPlanChecks: expectUpdate,
				Check:            check.That(cau021Resource).Key("timeouts.update").DoesNotExist(),
			},
			{
				Config:   cau021WithTimeouts(true, ""),
				PlanOnly: true,
			},
		},
	})
}

// TestUnitResourceConditionalAccessPolicy_53_ImportedThenUpdatedWithTimeouts covers the case reported on issue #4849:
// import never sets timeouts, so the first update of an imported policy whose configuration has a timeouts block failed.
func TestUnitResourceConditionalAccessPolicy_53_ImportedThenUpdatedWithTimeouts(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	// Steps 2 and 3 need the policy id, so they are filled in once step 1 has created it.
	steps := []resource.TestStep{{Config: cau021WithTimeouts(false, "300s")}, {Config: "# set by step 1"}, {Config: "# set by step 1"}}
	steps[0].Check = func(s *terraform.State) error {
		id := s.RootModule().Resources[cau021Resource].Primary.ID
		steps[1].Config = fmt.Sprintf("removed {\n  from = %s\n  lifecycle {\n    destroy = false\n  }\n}\n", cau021Resource)
		steps[2].Config = fmt.Sprintf("import {\n  to = %s\n  id = %q\n}\n", cau021Resource, id) + cau021WithTimeouts(true, "300s")
		return nil
	}
	steps[2].Check = resource.ComposeTestCheckFunc(
		check.That(cau021Resource).Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
		check.That(cau021Resource).Key("timeouts.update").HasValue("300s"),
	)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps:                    steps,
	})
}
