package graphBetaWinGetApp_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	winGetAppMocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/device_and_app_management/graph_beta/winget_app/mocks"
)

func setupMockEnvironment() (*mocks.Mocks, *winGetAppMocks.WinGetAppMock) {
	httpmock.Activate()
	mockClient := mocks.NewMocks()
	mockClient.AuthMocks.RegisterMocks()
	winGetAppMock := &winGetAppMocks.WinGetAppMock{}
	winGetAppMock.RegisterMocks()
	return mockClient, winGetAppMock
}

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test config " + filename + ": " + err.Error())
	}
	return config
}

func TestUnitResourceWinGetApp_01_ManualLifecycle(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, winGetAppMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer winGetAppMock.CleanupMockState()

	resourceName := resourceType + ".manual_lifecycle"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_manual_lifecycle-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceName).Key("package_identifier").HasValue("9NZVDKPMR9RD"),
					check.That(resourceName).Key("publisher").HasValue("Mozilla"),
					check.That(resourceName).Key("install_experience.run_as_account").HasValue("system"),
					check.That(resourceName).Key("notes").HasValue("Original WinGet notes"),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_manual_lifecycle-create.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
			{
				Config: loadUnitTestTerraform("resource_manual_lifecycle-update.tf"),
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
				Config:                  loadUnitTestTerraform("resource_manual_lifecycle-update.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
			{
				Config: loadUnitTestTerraform("resource_manual_lifecycle-clear_metadata.tf"),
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
				Config: loadUnitTestTerraform("resource_manual_lifecycle-set_icon.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("large_icon.type").HasValue("image/png"),
					check.That(resourceName).Key("large_icon.value").HasValue(fixtureIcon),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_manual_lifecycle-set_icon.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/01_manuallifecycle.json")
}

func TestUnitResourceWinGetApp_02_ExplicitIcon(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, winGetAppMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer winGetAppMock.CleanupMockState()

	resourceName := resourceType + ".explicit_icon"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_explicit_icon.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceName).Key("large_icon.type").HasValue("image/png"),
					check.That(resourceName).Key("large_icon.value").HasValue(fixtureIcon),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_explicit_icon.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/02_expliciticon.json")
}

func TestUnitResourceWinGetApp_03_Import(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, winGetAppMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer winGetAppMock.CleanupMockState()

	resourceName := resourceType + ".import_lifecycle"
	var id string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_import-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("id").IsSet(),
					resource.TestCheckResourceAttrWith(resourceName, "id", func(value string) error {
						id = value
						return nil
					}),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_import-create.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
			{
				Config: loadUnitTestTerraform("resource_import-detached.tf"),
			},
			{
				Config:             loadUnitTestTerraform("resource_import-create.tf"),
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
				Config: loadUnitTestTerraform("resource_import-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("automatically_generate_metadata").HasValue("false"),
					check.That(resourceName).Key("notes").HasValue("Original WinGet notes"),
				),
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/03_import.json")
}

func TestUnitResourceWinGetApp_04_StoreMetadata(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, winGetAppMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer winGetAppMock.CleanupMockState()

	resourceName := resourceType + ".store_metadata"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_store_metadata.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("display_name").HasValue("Mozilla Firefox"),
					check.That(resourceName).Key("publisher").HasValue("Mozilla"),
					check.That(resourceName).Key("description").IsSet(),
					check.That(resourceName).Key("automatically_generate_metadata").HasValue("true"),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_store_metadata.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/04_storemetadata.json")
}

func TestUnitResourceWinGetApp_05_StoreMetadataWithDisplayName(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, winGetAppMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer winGetAppMock.CleanupMockState()

	resourceName := resourceType + ".store_metadata_override"

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_store_metadata_override-create.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("display_name").HasValue("unit-test-winget-auto-metadata-override"),
					check.That(resourceName).Key("publisher").HasValue("Mozilla"),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_store_metadata_override-create.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
			{
				Config: loadUnitTestTerraform("resource_store_metadata_override-update.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceName, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("display_name").HasValue("unit-test-winget-auto-metadata-updated"),
					check.That(resourceName).Key("publisher").HasValue("Mozilla"),
				),
			},
			{
				Config:                  loadUnitTestTerraform("resource_store_metadata_override-update.tf"),
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"automatically_generate_metadata", "timeouts"},
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/05_storemetadatadisplayname.json")
}
