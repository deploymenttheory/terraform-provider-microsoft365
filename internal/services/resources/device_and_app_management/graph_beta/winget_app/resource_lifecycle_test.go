package graphBetaWinGetApp_test

import (
	"errors"
	"regexp"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	resourceType = "microsoft365_graph_beta_device_and_app_management_win_get_app"
	appAddress   = resourceType + ".test"
	fixtureIcon  = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jP1sAAAAASUVORK5CYII="
)

var errMissingWinGetAppID = errors.New("created WinGet app ID is missing")

func loadTestTerraform(t *testing.T, kind, name string) string {
	t.Helper()

	config, err := helpers.ParseHCLFile("tests/terraform/" + kind + "/resource_" + name + ".tf")
	if err != nil {
		t.Fatal(err)
	}
	return config
}

func manualLifecycleSteps(t *testing.T, kind string) []resource.TestStep {
	initial := loadTestTerraform(t, kind, "manual")
	updated := loadTestTerraform(t, kind, "manual_updated")
	cleared := loadTestTerraform(t, kind, "manual_cleared")
	withIcon := loadTestTerraform(t, kind, "manual_icon")
	return []resource.TestStep{
		{Config: initial, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttrSet(appAddress, "id"),
			resource.TestCheckResourceAttr(appAddress, "package_identifier", "9NZVDKPMR9RD"),
			resource.TestCheckResourceAttr(appAddress, "publisher", "Mozilla"),
			resource.TestCheckResourceAttr(appAddress, "install_experience.run_as_account", "system"),
			resource.TestCheckResourceAttr(appAddress, "notes", "Original WinGet notes"),
		)},
		{Config: initial, PlanOnly: true},
		{
			Config: updated,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(appAddress, plancheck.ResourceActionUpdate),
			}},
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(appAddress, "notes", "Updated WinGet notes"),
				resource.TestCheckResourceAttr(appAddress, "is_featured", "true"),
				resource.TestCheckResourceAttr(appAddress, "publisher", "Mozilla"),
			),
		},
		{Config: updated, PlanOnly: true},
		{Config: cleared, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckNoResourceAttr(appAddress, "notes"),
			resource.TestCheckNoResourceAttr(appAddress, "owner"),
			resource.TestCheckNoResourceAttr(appAddress, "developer"),
			resource.TestCheckNoResourceAttr(appAddress, "information_url"),
			resource.TestCheckNoResourceAttr(appAddress, "privacy_information_url"),
		)},
		{Config: cleared, PlanOnly: true},
		{Config: withIcon, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(appAddress, "large_icon.type", "image/png"),
			resource.TestCheckResourceAttr(appAddress, "large_icon.value", fixtureIcon),
		)},
		{Config: withIcon, PlanOnly: true},
	}
}

func iconSteps(t *testing.T, kind string) []resource.TestStep {
	config := loadTestTerraform(t, kind, "icon")
	return []resource.TestStep{
		{Config: config, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(appAddress, "large_icon.type", "image/png"),
			resource.TestCheckResourceAttr(appAddress, "large_icon.value", fixtureIcon),
		)},
		{Config: config, PlanOnly: true},
	}
}

func importSteps(t *testing.T, kind string, remember func(string)) []resource.TestStep {
	config := loadTestTerraform(t, kind, "manual")
	detached := loadTestTerraform(t, kind, "manual_detached")
	var id string
	return []resource.TestStep{
		{Config: config, Check: resource.TestCheckResourceAttrWith(appAddress, "id", func(value string) error {
			id = value
			remember(value)
			return nil
		})},
		{
			ResourceName:      appAddress,
			ImportState:       true,
			ImportStateVerify: true,
			// Publishing can finish between the initial apply and import.
			ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
		},
		{Config: detached},
		{
			Config:             config,
			ResourceName:       appAddress,
			ImportState:        true,
			ImportStatePersist: true,
			ImportStateIdFunc: func(_ *terraform.State) (string, error) {
				if id == "" {
					return "", errMissingWinGetAppID
				}
				return id, nil
			},
		},
		{Config: config, Check: resource.TestCheckResourceAttr(appAddress, "automatically_generate_metadata", "false")},
		{Config: config, PlanOnly: true},
	}
}

func storeMetadataSteps(t *testing.T, kind string) []resource.TestStep {
	config := loadTestTerraform(t, kind, "auto_metadata")
	return []resource.TestStep{
		{Config: config, Check: resource.ComposeTestCheckFunc(
			resource.TestMatchResourceAttr(appAddress, "display_name", regexp.MustCompile(`(?i)^(Mozilla )?Firefox`)),
			resource.TestMatchResourceAttr(appAddress, "publisher", regexp.MustCompile(`(?i)^Mozilla( Corporation)?$`)),
			resource.TestCheckResourceAttrSet(appAddress, "description"),
		)},
		{Config: config, PlanOnly: true},
	}
}

func storeMetadataOverrideSteps(t *testing.T, kind string) []resource.TestStep {
	config := loadTestTerraform(t, kind, "auto_metadata_override")
	updated := loadTestTerraform(t, kind, "auto_metadata_override_updated")
	return []resource.TestStep{
		{Config: config, Check: resource.TestMatchResourceAttr(
			appAddress, "display_name", regexp.MustCompile(`^acc-test-winget-5082-auto-metadata-override-[a-z0-9]{8}$`),
		)},
		{Config: config, PlanOnly: true},
		{
			Config: updated,
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(appAddress, plancheck.ResourceActionUpdate),
			}},
			Check: resource.TestMatchResourceAttr(
				appAddress, "display_name", regexp.MustCompile(`^acc-test-winget-5082-auto-metadata-updated-[a-z0-9]{8}$`),
			),
		},
		{Config: updated, PlanOnly: true},
	}
}
