package graphBetaWinGetApp_test

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/testlog"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaWinGetApp "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/device_and_app_management/graph_beta/winget_app"
)

var (
	resourceType          = graphBetaWinGetApp.ResourceName
	testResource          = graphBetaWinGetApp.WinGetAppTestResource{}
	errMissingWinGetAppID = errors.New("created WinGet app ID is missing")
)

const fixtureIcon = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jP1sAAAAASUVORK5CYII="

func loadAcceptanceTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/" + filename)
	if err != nil {
		panic("failed to load acceptance config " + filename + ": " + err.Error())
	}
	return config
}

func TestAccResourceWinGetApp_01_ManualLifecycle(t *testing.T) {
	resourceName := resourceType + ".manual_lifecycle"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: destroy.CheckDestroyedAllFunc(
			testResource,
			resourceType,
			30*time.Second,
		),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Creating manually configured WinGet app")
				},
				Config: loadAcceptanceTestTerraform("resource_manual_lifecycle-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).ExistsInGraph(testResource),
					check.That(resourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceName).Key("package_identifier").HasValue("9NZVDKPMR9RD"),
					check.That(resourceName).Key("publisher").HasValue("Mozilla"),
					check.That(resourceName).Key("install_experience.run_as_account").HasValue("system"),
					check.That(resourceName).Key("notes").HasValue("Original WinGet notes"),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_manual_lifecycle-create.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Updating WinGet notes and featured status")
				},
				Config: loadAcceptanceTestTerraform("resource_manual_lifecycle-update.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("notes").HasValue("Updated WinGet notes"),
					check.That(resourceName).Key("is_featured").HasValue("true"),
					check.That(resourceName).Key("publisher").HasValue("Mozilla"),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_manual_lifecycle-update.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Removing optional WinGet metadata")
				},
				Config: loadAcceptanceTestTerraform("resource_manual_lifecycle-clear_metadata.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("notes").DoesNotExist(),
					check.That(resourceName).Key("owner").DoesNotExist(),
					check.That(resourceName).Key("developer").DoesNotExist(),
					check.That(resourceName).Key("information_url").DoesNotExist(),
					check.That(resourceName).Key("privacy_information_url").DoesNotExist(),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Adding an icon to the existing WinGet app")
				},
				Config: loadAcceptanceTestTerraform("resource_manual_lifecycle-set_icon.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("large_icon.type").HasValue("image/png"),
					check.That(resourceName).Key("large_icon.value").HasValue(fixtureIcon),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_manual_lifecycle-set_icon.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
		},
	})
}

func TestAccResourceWinGetApp_02_ExplicitIcon(t *testing.T) {
	resourceName := resourceType + ".explicit_icon"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: destroy.CheckDestroyedAllFunc(
			testResource,
			resourceType,
			30*time.Second,
		),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Creating WinGet app with an explicit icon")
				},
				Config: loadAcceptanceTestTerraform("resource_explicit_icon.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).ExistsInGraph(testResource),
					check.That(resourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceName).Key("large_icon.type").HasValue("image/png"),
					check.That(resourceName).Key("large_icon.value").HasValue(fixtureIcon),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_explicit_icon.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
		},
	})
}

func TestAccResourceWinGetApp_03_Import(t *testing.T) {
	resourceName := resourceType + ".import_lifecycle"
	var id string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: destroy.CheckDestroyedAllFunc(
			testResource,
			resourceType,
			30*time.Second,
		),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Creating WinGet app for import")
				},
				Config: loadAcceptanceTestTerraform("resource_import-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).ExistsInGraph(testResource),
					check.That(resourceName).Key("id").IsSet(),
					resource.TestCheckResourceAttrWith(resourceName, "id", func(value string) error {
						id = value
						registerWinGetImportCleanup(t, id)
						return nil
					}),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_import-create.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Detaching the app from Terraform state")
				},
				Config: loadAcceptanceTestTerraform("resource_import-detached.tf"),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Importing the app into Terraform state")
				},
				Config:             loadAcceptanceTestTerraform("resource_import-create.tf"),
				ResourceName:       resourceName,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					if id == "" {
						return "", errMissingWinGetAppID
					}
					return id, nil
				},
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Applying the WinGet configuration after import")
				},
				Config: loadAcceptanceTestTerraform("resource_import-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("automatically_generate_metadata").HasValue("false"),
					check.That(resourceName).Key("notes").HasValue("Original WinGet notes"),
				),
			},
		},
	})
}

func TestAccResourceWinGetApp_04_StoreMetadata(t *testing.T) {
	resourceName := resourceType + ".store_metadata"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: destroy.CheckDestroyedAllFunc(
			testResource,
			resourceType,
			30*time.Second,
		),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Creating WinGet app with Store metadata")
				},
				Config: loadAcceptanceTestTerraform("resource_store_metadata.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).ExistsInGraph(testResource),
					check.That(resourceName).Key("display_name").MatchesRegex(regexp.MustCompile(`(?i)^(Mozilla )?Firefox`)),
					check.That(resourceName).Key("publisher").MatchesRegex(regexp.MustCompile(`(?i)^Mozilla( Corporation)?$`)),
					check.That(resourceName).Key("description").IsSet(),
					check.That(resourceName).Key("automatically_generate_metadata").HasValue("true"),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_store_metadata.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
		},
	})
}

func TestAccResourceWinGetApp_05_StoreMetadataWithDisplayName(t *testing.T) {
	resourceName := resourceType + ".store_metadata_override"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: destroy.CheckDestroyedAllFunc(
			testResource,
			resourceType,
			30*time.Second,
		),
		ExternalProviders: map[string]resource.ExternalProvider{
			"random": {
				Source:            "hashicorp/random",
				VersionConstraint: constants.ExternalProviderRandomVersion,
			},
		},
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Creating WinGet app with an explicit display name")
				},
				Config: loadAcceptanceTestTerraform("resource_store_metadata_override-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).ExistsInGraph(testResource),
					check.That(resourceName).Key("display_name").MatchesRegex(regexp.MustCompile(`^acc-test-winget-auto-metadata-override-[a-z0-9]{8}$`)),
					check.That(resourceName).Key("publisher").MatchesRegex(regexp.MustCompile(`(?i)^Mozilla( Corporation)?$`)),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_store_metadata_override-create.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Updating the explicit display name")
				},
				Config: loadAcceptanceTestTerraform("resource_store_metadata_override-update.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("display_name").MatchesRegex(regexp.MustCompile(`^acc-test-winget-auto-metadata-updated-[a-z0-9]{8}$`)),
					check.That(resourceName).Key("publisher").MatchesRegex(regexp.MustCompile(`(?i)^Mozilla( Corporation)?$`)),
				),
			},
			{
				PreConfig: func() {
					testlog.StepAction(resourceType, "Verifying imported WinGet app state")
				},
				Config:            loadAcceptanceTestTerraform("resource_store_metadata_override-update.tf"),
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				// Graph can finish publishing between applying and importing the app.
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts", "publishing_state", "upload_state"},
			},
		},
	})
}

func registerWinGetImportCleanup(t *testing.T, id string) {
	t.Helper()
	t.Cleanup(func() {
		// A failure while the app is detached can leave it outside Terraform state.
		client, err := acceptance.TestGraphClient()
		if err != nil {
			t.Errorf("get Graph client for WinGet fixture cleanup: %v", err)
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err = client.DeviceAppManagement().MobileApps().ByMobileAppId(id).Delete(ctx, nil)
		var responseError interface{ GetStatusCode() int }
		if err != nil && !(errors.As(err, &responseError) && responseError.GetStatusCode() == http.StatusNotFound) {
			t.Errorf("clean up WinGet fixture %s: %v", id, err)
		}
	})
}
