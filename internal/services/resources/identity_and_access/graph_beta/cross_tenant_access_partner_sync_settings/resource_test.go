package graphBetaCrossTenantAccessPartnerSyncSettings_test

import (
	"fmt"
	"regexp"
	"slices"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	syncMocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/cross_tenant_access_partner_sync_settings/mocks"
)

const unitTenantID = "12345678-1234-1234-1234-123456789012"

func setupMockEnvironment(t *testing.T) *syncMocks.CrossTenantAccessPartnerSyncSettingsMock {
	t.Helper()
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	syncMock := &syncMocks.CrossTenantAccessPartnerSyncSettingsMock{}
	syncMock.RegisterMocks()
	t.Cleanup(httpmock.DeactivateAndReset)
	t.Cleanup(syncMock.CleanupMockState)
	return syncMock
}

func setupErrorMockEnvironment(t *testing.T) {
	t.Helper()
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	syncMock := &syncMocks.CrossTenantAccessPartnerSyncSettingsMock{}
	syncMock.RegisterErrorMocks()
	t.Cleanup(httpmock.DeactivateAndReset)
	t.Cleanup(syncMock.CleanupMockState)
}

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test config " + filename + ": " + err.Error())
	}
	return config
}

// lastBody returns the body of the last recorded request with the given method.
func lastBody(m *syncMocks.CrossTenantAccessPartnerSyncSettingsMock, method string) (map[string]any, error) {
	requests := m.Requests(method)
	if len(requests) == 0 {
		return nil, fmt.Errorf("no %s request was sent", method)
	}
	return requests[len(requests)-1].Body, nil
}

// expectRequestCount checks how many requests with the given method were sent.
func expectRequestCount(m *syncMocks.CrossTenantAccessPartnerSyncSettingsMock, method string, want int) resource.TestCheckFunc {
	return func(*terraform.State) error {
		if got := len(m.Requests(method)); got != want {
			return fmt.Errorf("expected %d %s requests, got %d", want, method, got)
		}
		return nil
	}
}

// expectSyncAllowed checks the isSyncAllowed value of a setting in a recorded request body.
func expectSyncAllowed(body map[string]any, key string, want bool) error {
	setting, ok := body[key].(map[string]any)
	if !ok {
		return fmt.Errorf("request body has no %s object: %v", key, body)
	}
	if setting["isSyncAllowed"] != want {
		return fmt.Errorf("expected %s.isSyncAllowed=%t, got %v", key, want, setting["isSyncAllowed"])
	}
	return nil
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_01_Minimal creates user sync only with a single PUT that leaves group sync unset.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_01_Minimal(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_01_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("id").HasValue(unitTenantID),
					check.That(r).Key("tenant_id").HasValue(unitTenantID),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
					expectRequestCount(m, "PUT", 1),
					func(*terraform.State) error {
						body, err := lastBody(m, "PUT")
						if err != nil {
							return err
						}
						if body["tenantId"] != unitTenantID {
							return fmt.Errorf("PUT must carry tenantId, got %v", body["tenantId"])
						}
						if _, sent := body["groupSyncInbound"]; sent {
							return fmt.Errorf("PUT must omit an unset groupSyncInbound, got %v", body["groupSyncInbound"])
						}
						return expectSyncAllowed(body, "userSyncInbound", true)
					},
				),
			},
			{
				ResourceName:            r,
				ImportState:             true,
				ImportStateId:           unitTenantID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_02_Maximal creates user and group sync together in one PUT (issue #5025).
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_02_Maximal(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_02_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("id").HasValue(unitTenantID),
					check.That(r).Key("display_name").HasValue("Contoso partner sync"),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
					expectRequestCount(m, "PUT", 1),
					func(*terraform.State) error {
						body, err := lastBody(m, "PUT")
						if err != nil {
							return err
						}
						if err := expectSyncAllowed(body, "userSyncInbound", true); err != nil {
							return err
						}
						return expectSyncAllowed(body, "groupSyncInbound", true)
					},
				),
			},
			{
				ResourceName:            r,
				ImportState:             true,
				ImportStateId:           unitTenantID,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_03_UpdateMinimalToMaximal adds group sync with PATCH; a second PUT would return 409.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_03_UpdateMinimalToMaximal(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_01_minimal.tf")},
			{
				Config: loadUnitTestTerraform("resource_02_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(r, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("display_name").HasValue("Contoso partner sync"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
					expectRequestCount(m, "PUT", 1),
					expectRequestCount(m, "PATCH", 1),
					func(*terraform.State) error {
						body, err := lastBody(m, "PATCH")
						if err != nil {
							return err
						}
						if _, sent := body["tenantId"]; sent {
							return fmt.Errorf("PATCH must not carry tenantId")
						}
						if body["displayName"] != "Contoso partner sync" {
							return fmt.Errorf("PATCH must carry displayName, got %v", body["displayName"])
						}
						if err := expectSyncAllowed(body, "userSyncInbound", true); err != nil {
							return err
						}
						return expectSyncAllowed(body, "groupSyncInbound", true)
					},
				),
			},
			{Config: loadUnitTestTerraform("resource_02_maximal.tf"), PlanOnly: true},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_04_UpdateMaximalToMinimal clears group sync by sending groupSyncInbound as null.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_04_UpdateMaximalToMinimal(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
			{
				Config: loadUnitTestTerraform("resource_01_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
					check.That(r).Key("display_name").HasValue("Contoso partner sync"),
					func(*terraform.State) error {
						body, err := lastBody(m, "PATCH")
						if err != nil {
							return err
						}
						value, sent := body["groupSyncInbound"]
						if !sent || value != nil {
							return fmt.Errorf("PATCH must send groupSyncInbound as null, got sent=%t value=%v", sent, value)
						}
						return nil
					},
				),
			},
			{Config: loadUnitTestTerraform("resource_01_minimal.tf"), PlanOnly: true},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_05_DisableBoth switches user and group sync off in one PATCH.
// Graph rejects group sync without user sync, so separate writes in the wrong order would fail.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_05_DisableBoth(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
			{
				Config: loadUnitTestTerraform("resource_03_sync_disabled.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("false"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("false"),
					expectRequestCount(m, "PATCH", 1),
					func(*terraform.State) error {
						body, err := lastBody(m, "PATCH")
						if err != nil {
							return err
						}
						if err := expectSyncAllowed(body, "userSyncInbound", false); err != nil {
							return err
						}
						return expectSyncAllowed(body, "groupSyncInbound", false)
					},
				),
			},
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_06_GroupWithoutUser rejects group sync without user sync before any request.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_06_GroupWithoutUser(t *testing.T) {
	m := setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_04_group_without_user.tf"),
				ExpectError: regexp.MustCompile(`Group sync requires user sync`),
			},
		},
	})
	if requests := m.Requests("PUT"); len(requests) != 0 {
		t.Fatalf("expected no PUT for an invalid configuration, got %d", len(requests))
	}
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_07_MissingPartner surfaces Graph's 404 when the partner configuration does not exist.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_07_MissingPartner(t *testing.T) {
	setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_05_missing_partner.tf"),
				ExpectError: regexp.MustCompile(`(?i)404|not found|company information`),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_08_ExistingPolicy surfaces Graph's 409 when a policy already exists, which must be imported.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_08_ExistingPolicy(t *testing.T) {
	m := setupMockEnvironment(t)
	m.SeedPolicy(unitTenantID, map[string]any{"displayName": nil, "userSyncInbound": map[string]any{"isSyncAllowed": true}, "groupSyncInbound": nil})
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_01_minimal.tf"),
				ExpectError: regexp.MustCompile(`(?i)409|conflict`),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_09_InvalidTenantID rejects a tenant_id that is not a GUID.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_09_InvalidTenantID(t *testing.T) {
	setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_06_invalid_tenant_id.tf"),
				ExpectError: regexp.MustCompile(`must be a valid GUID`),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_10_TenantChangeReplaces replaces the resource when tenant_id changes.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_10_TenantChangeReplaces(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_01_minimal.tf")},
			{
				Config: loadUnitTestTerraform("resource_07_replace_tenant.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(r, plancheck.ResourceActionDestroyBeforeCreate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("tenant_id").HasValue("87654321-4321-4321-4321-210987654321"),
					expectRequestCount(m, "PUT", 2),
					expectRequestCount(m, "DELETE", 1),
				),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_11_Drift detects a remote change and restores it with PATCH.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_11_Drift(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
			{
				PreConfig: func() {
					m.SeedPolicy(unitTenantID, map[string]any{"displayName": "Contoso partner sync", "userSyncInbound": map[string]any{"isSyncAllowed": true}, "groupSyncInbound": map[string]any{"isSyncAllowed": false}})
				},
				Config:             loadUnitTestTerraform("resource_02_maximal.tf"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{
				Config: loadUnitTestTerraform("resource_02_maximal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
					expectRequestCount(m, "PATCH", 1),
				),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_12_DeleteWaitsForPropagation keeps state until three consecutive GETs return 404.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_12_DeleteWaitsForPropagation(t *testing.T) {
	m := setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			statuses := m.ReadsAfterDelete(unitTenantID)
			want := append(slices.Repeat([]int{200}, syncMocks.DeleteLagReads), 404, 404, 404)
			if !slices.Equal(statuses, want) {
				return fmt.Errorf("expected GET statuses %v after DELETE, got %v", want, statuses)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_13_Forbidden reports missing permissions.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_13_Forbidden(t *testing.T) {
	setupErrorMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_01_minimal.tf"),
				ExpectError: regexp.MustCompile(`(?i)403|forbidden|privileges`),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_14_UnmanagedCreate creates with both flags omitted: the PUT carries
// neither sync object (never an object without isSyncAllowed) and the null remote settings read back as null.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_14_UnmanagedCreate(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_08_unmanaged.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.%").HasValue("1"),
					check.That(r).Key("user_sync_inbound.is_sync_allowed").DoesNotExist(),
					check.That(r).Key("group_sync_inbound.%").HasValue("1"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").DoesNotExist(),
					func(*terraform.State) error {
						body, err := lastBody(m, "PUT")
						if err != nil {
							return err
						}
						for _, key := range []string{"userSyncInbound", "groupSyncInbound"} {
							if _, sent := body[key]; sent {
								return fmt.Errorf("PUT must omit %s when is_sync_allowed is unmanaged, got %v", key, body[key])
							}
						}
						return nil
					},
				),
			},
			{Config: loadUnitTestTerraform("resource_08_unmanaged.tf"), PlanOnly: true},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_15_UnmanagedKeepsValues removes both flags from the configuration:
// the PATCH omits both sync objects, so Graph keeps the stored values and state keeps reading them.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_15_UnmanagedKeepsValues(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
			{
				Config: loadUnitTestTerraform("resource_08_unmanaged.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(r).Key("user_sync_inbound.is_sync_allowed").HasValue("true"),
					check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("true"),
					func(*terraform.State) error {
						for _, request := range m.Requests("PATCH") {
							for _, key := range []string{"userSyncInbound", "groupSyncInbound"} {
								if setting, sent := request.Body[key].(map[string]any); sent && setting["isSyncAllowed"] == nil {
									return fmt.Errorf("PATCH sent %s without isSyncAllowed: %v", key, request.Body)
								}
							}
						}
						return nil
					},
				),
			},
			{Config: loadUnitTestTerraform("resource_08_unmanaged.tf"), PlanOnly: true},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_16_UnmanagedIgnoresRemoteChange reads an out-of-band change to an
// unmanaged flag into state without planning a change back.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_16_UnmanagedIgnoresRemoteChange(t *testing.T) {
	m := setupMockEnvironment(t)
	r := resourceType + ".test"
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: loadUnitTestTerraform("resource_02_maximal.tf")},
			{Config: loadUnitTestTerraform("resource_08_unmanaged.tf")},
			{
				PreConfig: func() {
					m.SeedPolicy(unitTenantID, map[string]any{"displayName": "Contoso partner sync", "userSyncInbound": map[string]any{"isSyncAllowed": true}, "groupSyncInbound": map[string]any{"isSyncAllowed": false}})
				},
				Config:   loadUnitTestTerraform("resource_08_unmanaged.tf"),
				PlanOnly: true,
			},
			{
				Config: loadUnitTestTerraform("resource_08_unmanaged.tf"),
				Check:  check.That(r).Key("group_sync_inbound.is_sync_allowed").HasValue("false"),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_17_GroupWithUnmanagedUser passes plan validation when user sync is
// unmanaged; Graph then rejects group sync because no user sync is stored.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_17_GroupWithUnmanagedUser(t *testing.T) {
	setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_09_group_with_unmanaged_user.tf"),
				ExpectError: regexp.MustCompile(`Bad Request - 400`),
			},
		},
	})
}

// TestUnitResourceCrossTenantAccessPartnerSyncSettings_18_DeleteRetriesMissedDelete re-sends DELETE when the first one
// returns 404 but GET keeps returning the policy.
func TestUnitResourceCrossTenantAccessPartnerSyncSettings_18_DeleteRetriesMissedDelete(t *testing.T) {
	m := setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		CheckDestroy: func(*terraform.State) error {
			deletes := m.Requests("DELETE")
			if len(deletes) != 2 || deletes[0].Status != 404 || deletes[1].Status != 204 {
				return fmt.Errorf("expected a missed DELETE (404) followed by a retried DELETE (204), got %v", deletes)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_01_minimal.tf"),
				Check: func(*terraform.State) error {
					m.MissNextDelete(unitTenantID)
					return nil
				},
			},
		},
	})
}
