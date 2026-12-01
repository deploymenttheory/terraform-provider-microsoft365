package graphBetaAuthorizationPolicy_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	policy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/authorization_policy"
	policymocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/authorization_policy/mocks"
)

func setupMockEnvironment(t *testing.T) *policymocks.AuthorizationPolicyMock {
	t.Helper()
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	m := &policymocks.AuthorizationPolicyMock{}
	m.RegisterMocks()
	t.Cleanup(httpmock.DeactivateAndReset)
	t.Cleanup(m.CleanupMockState)
	return m
}

// loadUnitTestTerraform loads a configuration from the unit test fixtures.
func loadUnitTestTerraform(t *testing.T, name string) string {
	t.Helper()
	hcl, err := helpers.ParseHCLFile("tests/terraform/unit/resource_" + name + ".tf")
	require.NoError(t, err)
	return hcl
}

// TestUnitResourceAuthorizationPolicy_01_Lifecycle verifies lifecycle behavior.
func TestUnitResourceAuthorizationPolicy_01_Lifecycle(t *testing.T) {
	m := setupMockEnvironment(t)
	address := policy.ResourceName + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform(t, "minimal"), Check: resource.ComposeTestCheckFunc(
				check.That(address).Key("id").HasValue("authorizationPolicy"),
				check.That(address).Key("allow_invites_from").HasValue("adminsAndGuestInviters"),
				check.That(address).Key("allowed_to_use_sspr").HasValue("true"),
				check.That(address).
					Key("default_user_role_permissions.allowed_to_create_apps").
					HasValue("true"),
			)},
			{Config: loadUnitTestTerraform(t, "complete"), Check: resource.ComposeTestCheckFunc(
				check.That(address).Key("allow_invites_from").HasValue("none"),
				check.That(address).Key("allow_user_consent_for_risky_apps").HasValue("false"),
				check.That(address).
					Key("guest_user_role_id").
					HasValue("2af84b1e-32c8-42b7-82bc-daa82404023b"),
				check.That(address).Key("enabled_preview_features.#").HasValue("1"),
				check.That(address).
					Key("default_user_role_permissions.allowed_to_create_apps").
					HasValue("false"),
			)},
			{
				ResourceName:      address,
				ImportState:       true,
				ImportStateId:     "authorizationPolicy",
				ImportStateVerify: true,
			},
			{Config: loadUnitTestTerraform(t, "empty_sets"), Check: resource.ComposeTestCheckFunc(
				check.That(address).Key("enabled_preview_features.#").HasValue("0"),
				check.That(address).
					Key("permission_grant_policy_ids_assigned_to_default_user_role.#").
					HasValue("0"),
				check.That(address).
					Key("default_user_role_permissions.allowed_to_create_security_groups").
					HasValue("false"),
			)},
			{Config: loadUnitTestTerraform(t, "empty_sets"), PlanOnly: true},
			{Config: loadUnitTestTerraform(t, "empty_sets"), Destroy: true},
		},
	})
	invites, patches := m.Snapshot()
	require.Equal(t, "none", invites)
	require.Equal(t, 6, patches)
	for _, url := range []string{policymocks.URL, policymocks.PatchURL} {
		require.Zero(t, httpmock.GetCallCountInfo()["DELETE "+url])
		require.Zero(t, httpmock.GetCallCountInfo()["POST "+url])
	}
}

// TestUnitResourceAuthorizationPolicy_02_Validation verifies validation behavior.
func TestUnitResourceAuthorizationPolicy_02_Validation(t *testing.T) {
	for _, name := range []string{"invalid_invites", "invalid_role"} {
		t.Run(name, func(t *testing.T) {
			setupMockEnvironment(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      loadUnitTestTerraform(t, name),
						ExpectError: regexp.MustCompile(`value must be one of`),
					},
				},
			})
		})
	}
}

// TestUnitResourceAuthorizationPolicy_03_Drift verifies drift behavior.
func TestUnitResourceAuthorizationPolicy_03_Drift(t *testing.T) {
	m := setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform(t, "minimal")},
			{
				PreConfig: func() { m.SetInvites("everyone") },
				Config:    loadUnitTestTerraform(t, "minimal"),
				Check: check.That(policy.ResourceName + ".test").
					Key("allow_invites_from").
					HasValue("adminsAndGuestInviters"),
			},
		},
	})
}

// TestUnitResourceAuthorizationPolicy_04_Forbidden verifies forbidden behavior.
func TestUnitResourceAuthorizationPolicy_04_Forbidden(t *testing.T) {
	m := setupMockEnvironment(t)
	m.RegisterErrorMocks()
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform(t, "minimal"),
				ExpectError: regexp.MustCompile(`(?i)(permission|privilege|forbidden|access)`),
			},
		},
	})
}

// patchKeys returns the sorted property names of a PATCH body, ignoring OData annotations.
func patchKeys(body map[string]any) []string {
	keys := make([]string, 0, len(body))
	for key := range body {
		if !strings.HasPrefix(key, "@odata.") {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

// expectPatchKeys checks that a PATCH body carries exactly the configured properties.
func expectPatchKeys(name string, body map[string]any, want ...string) error {
	if got := patchKeys(body); !slices.Equal(got, want) {
		return fmt.Errorf("%s PATCH sent %v, want only %v", name, got, want)
	}
	return nil
}

// TestUnitResourceAuthorizationPolicy_05_PartialConfiguration manages a subset of the policy (issue #5024).
// Unconfigured settings are not sent and keep the service values Graph returns.
func TestUnitResourceAuthorizationPolicy_05_PartialConfiguration(t *testing.T) {
	m := setupMockEnvironment(t)
	address := policy.ResourceName + ".test"
	patchCount := func() int { _, patches := m.Snapshot(); return patches }
	var patchesBeforeRemoval int
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform(t, "partial"),
				Check: resource.ComposeTestCheckFunc(
					check.That(address).Key("allow_invites_from").HasValue("adminsAndGuestInviters"),
					check.That(address).Key("guest_user_role_id").HasValue("2af84b1e-32c8-42b7-82bc-daa82404023b"),
					check.That(address).Key("allowed_to_use_sspr").HasValue("true"),
					check.That(address).Key("block_msol_powershell").HasValue("false"),
					check.That(address).Key("default_user_role_permissions.allowed_to_create_tenants").HasValue("true"),
					func(*terraform.State) error {
						if patches := patchCount(); patches != 1 {
							return fmt.Errorf("expected one PATCH, got %d", patches)
						}
						return expectPatchKeys("create", m.LastPatch(), "allowInvitesFrom", "guestUserRoleId")
					},
				),
			},
			{Config: loadUnitTestTerraform(t, "partial"), PlanOnly: true},
			{
				Config: loadUnitTestTerraform(t, "partial_nested"),
				Check: resource.ComposeTestCheckFunc(
					check.That(address).Key("allow_invites_from").HasValue("adminsAndGuestInviters"),
					check.That(address).Key("default_user_role_permissions.allowed_to_create_tenants").HasValue("false"),
					check.That(address).Key("default_user_role_permissions.allowed_to_create_apps").HasValue("true"),
					check.That(address).Key("block_msol_powershell").HasValue("false"),
					func(*terraform.State) error {
						settings := m.LastSettingsPatch()
						if err := expectPatchKeys("update", settings, "allowInvitesFrom", "defaultUserRolePermissions", "guestUserRoleId"); err != nil {
							return err
						}
						permissions, ok := settings["defaultUserRolePermissions"].(map[string]any)
						if !ok {
							return fmt.Errorf("defaultUserRolePermissions was not an object: %v", settings["defaultUserRolePermissions"])
						}
						if err := expectPatchKeys("defaultUserRolePermissions", permissions, "allowedToCreateTenants"); err != nil {
							return err
						}
						patchesBeforeRemoval = patchCount()
						return nil
					},
				),
			},
			{Config: loadUnitTestTerraform(t, "partial_nested"), PlanOnly: true},
			// Removing the nested block stops managing it without reverting the service value.
			{
				Config: loadUnitTestTerraform(t, "partial"),
				Check: resource.ComposeTestCheckFunc(
					check.That(address).Key("default_user_role_permissions.allowed_to_create_tenants").HasValue("false"),
					func(*terraform.State) error {
						if patches := patchCount(); patches != patchesBeforeRemoval {
							return fmt.Errorf("expected no PATCH after removing the block, got %d more", patches-patchesBeforeRemoval)
						}
						return nil
					},
				),
			},
		},
	})
}

// TestUnitResourceAuthorizationPolicy_06_NullRiskyAppConsent keeps a service null without sending it.
func TestUnitResourceAuthorizationPolicy_06_NullRiskyAppConsent(t *testing.T) {
	m := setupMockEnvironment(t)
	address := policy.ResourceName + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:             loadUnitTestTerraform(t, "risky_apps_omitted"),
				ResourceName:       address,
				ImportState:        true,
				ImportStateId:      "authorizationPolicy",
				ImportStatePersist: true,
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					if _, ok := states[0].Attributes["allow_user_consent_for_risky_apps"]; ok {
						return fmt.Errorf("allow_user_consent_for_risky_apps should be null after import")
					}
					return nil
				},
			},
			{Config: loadUnitTestTerraform(t, "risky_apps_omitted"), PlanOnly: true},
			{
				Config: loadUnitTestTerraform(t, "risky_apps_omitted_update"),
				Check: resource.ComposeTestCheckFunc(
					check.That(address).Key("allow_invites_from").HasValue("none"),
					check.That(address).Key("allow_user_consent_for_risky_apps").DoesNotExist(),
					func(*terraform.State) error {
						if _, ok := m.LastSettingsPatch()["allowUserConsentForRiskyApps"]; ok {
							return fmt.Errorf("PATCH must omit allowUserConsentForRiskyApps")
						}
						return nil
					},
				),
			},
			{Config: loadUnitTestTerraform(t, "risky_apps_omitted_update"), PlanOnly: true},
			{
				Config: loadUnitTestTerraform(t, "risky_apps_false"),
				Check: resource.ComposeTestCheckFunc(
					check.That(address).Key("allow_user_consent_for_risky_apps").HasValue("false"),
					func(*terraform.State) error {
						if value, ok := m.LastSettingsPatch()["allowUserConsentForRiskyApps"]; !ok || value != false {
							return fmt.Errorf("PATCH must send allowUserConsentForRiskyApps=false, got %v", value)
						}
						return nil
					},
				),
			},
			// Removing the attribute keeps the last service value instead of planning a reset.
			{
				Config: loadUnitTestTerraform(t, "risky_apps_omitted_update"),
				Check: resource.ComposeTestCheckFunc(
					check.That(address).Key("allow_user_consent_for_risky_apps").HasValue("false"),
					func(*terraform.State) error {
						if _, patches := m.Snapshot(); patches != 4 {
							return fmt.Errorf("expected no PATCH after removing the attribute, got %d PATCHes", patches)
						}
						return nil
					},
				),
			},
		},
	})
}
