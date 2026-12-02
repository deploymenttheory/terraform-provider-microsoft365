package graphBetaCrossTenantAccessPartnerSyncSettings_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/destroy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/testlog"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	graphBetaCrossTenantAccessPartnerSyncSettings "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/cross_tenant_access_partner_sync_settings"
)

// testTenantID is the partner tenant the acceptance fixtures configure. Each fixture creates its partner configuration
// first and hard-deletes it on destroy. It differs from the cross_tenant_access_partner_settings partner because the
// scheduled run can execute both packages at once, and a tenant can have only one partner configuration per partner.
const testTenantID = "6babcaad-604b-40ac-a9d7-9fd97c0b779f"

var (
	// Resource type name from the resource package
	resourceType = graphBetaCrossTenantAccessPartnerSyncSettings.ResourceName

	// testResource is the test resource implementation for partner identity synchronization policies
	testResource = graphBetaCrossTenantAccessPartnerSyncSettings.CrossTenantAccessPartnerSyncSettingsTestResource{}

	externalProviders = map[string]resource.ExternalProvider{
		"random": {
			Source:            "hashicorp/random",
			VersionConstraint: constants.ExternalProviderRandomVersion,
		},
	}
)

// loadAcceptanceTestTerraform loads a configuration from the acceptance fixtures.
func loadAcceptanceTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/acceptance/" + filename)
	if err != nil {
		panic(fmt.Sprintf("failed to load acceptance config %s: %s", filename, err.Error()))
	}
	return acceptance.ConfiguredM365ProviderBlock(config)
}

// waitForReplication gives Graph time to replicate a new partner configuration and policy. A create's read-back can
// succeed while the next GET, such as the post-apply refresh or an import, lands on a replica that still returns 404.
func waitForReplication(_ *terraform.State) error {
	testlog.WaitForConsistency("cross-tenant access partner sync settings", 20*time.Second)
	time.Sleep(20 * time.Second)
	return nil
}

// TestAccResourceCrossTenantAccessPartnerSyncSettings_01_Minimal creates inbound user synchronization only and imports it.
func TestAccResourceCrossTenantAccessPartnerSyncSettings_01_Minimal(t *testing.T) {
	r := resourceType + ".test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders:        externalProviders,
		CheckDestroy:             destroy.CheckDestroyedAllFunc(testResource, resourceType, 60*time.Second),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating partner sync settings with user sync only") },
				Config:    loadAcceptanceTestTerraform("resource_01_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					waitForReplication,
					check.That(r).ExistsInGraph(testResource),
					check.That(r).Key("id").HasValue(testTenantID),
					check.That(r).Key("tenant_id").HasValue(testTenantID),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
				),
			},
			{
				PreConfig:               func() { testlog.StepAction(resourceType, "Importing partner sync settings") },
				ResourceName:            r,
				ImportState:             true,
				ImportStateId:           testTenantID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{Config: loadAcceptanceTestTerraform("resource_01_minimal.tf"), PlanOnly: true},
		},
	})
}

// TestAccResourceCrossTenantAccessPartnerSyncSettings_02_Maximal creates inbound user and group synchronization together and imports it (issue #5025).
func TestAccResourceCrossTenantAccessPartnerSyncSettings_02_Maximal(t *testing.T) {
	r := resourceType + ".test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders:        externalProviders,
		CheckDestroy:             destroy.CheckDestroyedAllFunc(testResource, resourceType, 60*time.Second),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating partner sync settings with user and group sync") },
				Config:    loadAcceptanceTestTerraform("resource_02_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					waitForReplication,
					check.That(r).ExistsInGraph(testResource),
					check.That(r).Key("id").HasValue(testTenantID),
					check.That(r).Key("display_name").HasValue("acc-test partner sync"),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
				),
			},
			{
				PreConfig:               func() { testlog.StepAction(resourceType, "Importing partner sync settings") },
				ResourceName:            r,
				ImportState:             true,
				ImportStateId:           testTenantID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
			{Config: loadAcceptanceTestTerraform("resource_02_maximal.tf"), PlanOnly: true},
		},
	})
}

// TestAccResourceCrossTenantAccessPartnerSyncSettings_03_Updates walks the PATCH paths: add group sync, unmanage both flags
// (values kept), switch both off together, then remove the group block so group sync is cleared.
func TestAccResourceCrossTenantAccessPartnerSyncSettings_03_Updates(t *testing.T) {
	r := resourceType + ".test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders:        externalProviders,
		CheckDestroy:             destroy.CheckDestroyedAllFunc(testResource, resourceType, 60*time.Second),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating partner sync settings with user sync only") },
				Config:    loadAcceptanceTestTerraform("resource_01_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					waitForReplication,
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
				),
			},
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Adding group sync and a display name") },
				Config:    loadAcceptanceTestTerraform("resource_02_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("display_name").HasValue("acc-test partner sync"),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
				),
			},
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Unmanaging both flags; stored values must be kept") },
				Config:    loadAcceptanceTestTerraform("resource_04_unmanaged.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
				),
			},
			{Config: loadAcceptanceTestTerraform("resource_04_unmanaged.tf"), PlanOnly: true},
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Switching user and group sync off together") },
				Config:    loadAcceptanceTestTerraform("resource_03_sync_disabled.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("false"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("false"),
				),
			},
			{Config: loadAcceptanceTestTerraform("resource_03_sync_disabled.tf"), PlanOnly: true},
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Removing the group block to clear group sync") },
				Config:    loadAcceptanceTestTerraform("resource_01_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
				),
			},
			{Config: loadAcceptanceTestTerraform("resource_01_minimal.tf"), PlanOnly: true},
		},
	})
}

// TestAccResourceCrossTenantAccessPartnerSyncSettings_04_UnmanagedCreate creates with both flags omitted. The PUT sends no
// sync objects, Graph stores none, and both flags read back as null with no planned change.
func TestAccResourceCrossTenantAccessPartnerSyncSettings_04_UnmanagedCreate(t *testing.T) {
	r := resourceType + ".test"
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { mocks.TestAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		ExternalProviders:        externalProviders,
		CheckDestroy:             destroy.CheckDestroyedAllFunc(testResource, resourceType, 60*time.Second),
		Steps: []resource.TestStep{
			{
				PreConfig: func() { testlog.StepAction(resourceType, "Creating partner sync settings with unmanaged flags") },
				Config:    loadAcceptanceTestTerraform("resource_04_unmanaged.tf"),
				Check: resource.ComposeTestCheckFunc(
					waitForReplication,
					check.That(r).ExistsInGraph(testResource),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").DoesNotExist(),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
				),
			},
			{Config: loadAcceptanceTestTerraform("resource_04_unmanaged.tf"), PlanOnly: true},
		},
	})
}
