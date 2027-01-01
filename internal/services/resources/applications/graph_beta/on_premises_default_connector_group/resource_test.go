package graphBetaApplicationsOnPremisesDefaultConnectorGroup_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaApplicationsOnPremisesDefaultConnectorGroup "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/applications/graph_beta/on_premises_default_connector_group"
	defaultConnectorGroupMocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/applications/graph_beta/on_premises_default_connector_group/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"
)

const resourceAddress = graphBetaApplicationsOnPremisesDefaultConnectorGroup.ResourceName + ".test"

func setupMocks(t *testing.T, register func(*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock)) *mocks.RequestCapture {
	t.Helper()
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	mock := &defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock{}
	register(mock)
	t.Cleanup(func() {
		mock.CleanupMockState()
		httpmock.DeactivateAndReset()
	})
	return mocks.CaptureGraphRequests(t)
}

func loadConfig(t *testing.T, filename string) string {
	t.Helper()
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		t.Fatalf("failed to load config %s: %v", filename, err)
	}
	return config
}

// checkDefaultRetained fails if destroy deleted the default connector group.
func checkDefaultRetained(region string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		group := defaultConnectorGroupMocks.DefaultConnectorGroup()
		if group == nil {
			return fmt.Errorf("default connector group was deleted")
		}
		if group["region"] != region {
			return fmt.Errorf("default connector group region = %v, want %s", group["region"], region)
		}
		return nil
	}
}

func TestUnitResourceDefaultConnectorGroup_01_Lifecycle(t *testing.T) {
	capture := setupMocks(t, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterMocks)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		CheckDestroy:             checkDefaultRetained("asia"),
		Steps: []resource.TestStep{
			{
				// Adopting with nothing configured sends no PATCH.
				Config: loadConfig(t, "resource_adopt.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceAddress, "id", defaultConnectorGroupMocks.DefaultConnectorGroupID),
					resource.TestCheckResourceAttr(resourceAddress, "name", "Default"),
					resource.TestCheckResourceAttr(resourceAddress, "region", "japan"),
					resource.TestCheckResourceAttr(resourceAddress, "connector_group_type", "applicationProxy"),
				),
			},
			{
				// Only the changed region is sent.
				Config: loadConfig(t, "resource_region.tf"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceAddress, "name", "Default"),
					resource.TestCheckResourceAttr(resourceAddress, "region", "asia"),
				),
			},
			{
				ResourceName:            resourceAddress,
				ImportState:             true,
				ImportStateId:           "D45B8113-F74E-478B-8F6B-D94458A8F6F1",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/lifecycle.json")
}

func TestUnitResourceDefaultConnectorGroup_02_AdoptWithChanges(t *testing.T) {
	capture := setupMocks(t, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterMocks)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		CheckDestroy:             checkDefaultRetained("eur"),
		Steps: []resource.TestStep{{
			Config: loadConfig(t, "resource_adopt_with_changes.tf"),
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(resourceAddress, "id", defaultConnectorGroupMocks.DefaultConnectorGroupID),
				resource.TestCheckResourceAttr(resourceAddress, "name", "Default renamed"),
				resource.TestCheckResourceAttr(resourceAddress, "region", "eur"),
			),
		}},
	})
	capture.AssertMatchesFixture(t, "tests/requests/adopt_with_changes.json")
}

func TestUnitResourceDefaultConnectorGroup_03_RejectNonDefaultImport(t *testing.T) {
	setupMocks(t, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterMocks)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:        loadConfig(t, "resource_adopt.tf"),
			ResourceName:  resourceAddress,
			ImportState:   true,
			ImportStateId: defaultConnectorGroupMocks.OtherConnectorGroupID,
			ExpectError:   regexp.MustCompile(`Not the default connector group`),
		}},
	})
}

func TestUnitResourceDefaultConnectorGroup_05_InvalidImportID(t *testing.T) {
	setupMocks(t, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterMocks)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config:        loadConfig(t, "resource_adopt.tf"),
			ResourceName:  resourceAddress,
			ImportState:   true,
			ImportStateId: "not-a-guid",
			ExpectError:   regexp.MustCompile(`Invalid import ID`),
		}},
	})
}

func TestUnitResourceDefaultConnectorGroup_04_Errors(t *testing.T) {
	tests := []struct {
		name, config, expected string
		register               func(*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock)
	}{
		{"no_default", "resource_adopt.tf", `no connector group with isDefault = true found`, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterNoDefaultMocks},
		{"forbidden", "resource_adopt.tf", `Forbidden - 403`, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterErrorMocks},
		{"invalid_region", "resource_invalid_region.tf", `Invalid Attribute Value Match`, (*defaultConnectorGroupMocks.OnPremisesDefaultConnectorGroupMock).RegisterMocks},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupMocks(t, tt.register)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
				Steps: []resource.TestStep{{
					Config:      loadConfig(t, tt.config),
					ExpectError: regexp.MustCompile(tt.expected),
				}},
			})
		})
	}
}
