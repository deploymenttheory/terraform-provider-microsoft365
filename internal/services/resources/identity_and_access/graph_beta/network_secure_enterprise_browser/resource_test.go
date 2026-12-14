package graphBetaNetworkSecureEnterpriseBrowser_test

import (
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"
	"github.com/stretchr/testify/require"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	target "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_secure_enterprise_browser"
	browsermocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/network_secure_enterprise_browser/mocks"
)

const (
	resourceType = target.ResourceName
	singletonID  = "secureEnterpriseBrowserConfig"
)

func setupMockEnvironment(t *testing.T) *browsermocks.Mock {
	t.Helper()
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	m := &browsermocks.Mock{}
	m.RegisterMocks()
	t.Cleanup(func() { httpmock.DeactivateAndReset(); m.CleanupMockState() })
	return m
}

func setupErrorMockEnvironment(t *testing.T) *browsermocks.Mock {
	t.Helper()
	m := setupMockEnvironment(t)
	m.RegisterErrorMocks()
	return m
}

func checkSettings(internet, private string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		check.That(resourceType+".test").Key("id").HasValue(singletonID),
		check.That(resourceType+".test").Key("internet_access_enabled").HasValue(internet),
		check.That(resourceType+".test").Key("private_access_enabled").HasValue(private),
	)
}

// Adopt writes both settings, a later change writes only that setting, and destroy sends nothing.
func TestUnitResourceNetworkSecureEnterpriseBrowser_01_Lifecycle(t *testing.T) {
	m := setupMockEnvironment(t)
	capture := mocks.CaptureGraphRequests(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: mocks.LoadUnitTerraformConfig("both_settings.tf"), Check: checkSettings("true", "false")},
			{
				ResourceName:      resourceType + ".test",
				ImportState:       true,
				ImportStateId:     singletonID,
				ImportStateVerify: true,
			},
			{Config: mocks.LoadUnitTerraformConfig("both_settings.tf"), PlanOnly: true},
			{Config: mocks.LoadUnitTerraformConfig("both_settings_updated.tf"), Check: checkSettings("true", "true")},
			{Config: mocks.LoadUnitTerraformConfig("both_settings_updated.tf"), PlanOnly: true},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/01_lifecycle.json")
	m.Lock()
	defer m.Unlock()
	require.Equal(t, []map[string]any{
		{"internetAccess": map[string]any{"isEnabled": true}, "privateAccess": map[string]any{"isEnabled": false}},
		{"privateAccess": map[string]any{"isEnabled": true}},
	}, m.Patches)
	require.Equal(t, map[string]any{"isEnabled": true}, m.State["internetAccess"], "destroy must keep the remote settings")
	require.Equal(t, map[string]any{"isEnabled": true}, m.State["privateAccess"], "destroy must keep the remote settings")
	require.NotContains(t, m.Methods, "POST")
	require.NotContains(t, m.Methods, "DELETE")
}

// An omitted setting is read from Graph and never written, including after it drifts.
func TestUnitResourceNetworkSecureEnterpriseBrowser_02_OmittedSetting(t *testing.T) {
	m := setupMockEnvironment(t)
	m.SetEnabled(true, false)
	capture := mocks.CaptureGraphRequests(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: mocks.LoadUnitTerraformConfig("private_access_only.tf"), Check: checkSettings("true", "true")},
			{Config: mocks.LoadUnitTerraformConfig("private_access_only.tf"), PlanOnly: true},
			{
				PreConfig: func() { m.SetEnabled(false, true) },
				Config:    mocks.LoadUnitTerraformConfig("private_access_only.tf"),
				PlanOnly:  true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/02_omitted_setting.json")
	m.Lock()
	defer m.Unlock()
	require.Equal(t, []map[string]any{{"privateAccess": map[string]any{"isEnabled": true}}}, m.Patches)
}

// With no setting configured, adoption only reads.
func TestUnitResourceNetworkSecureEnterpriseBrowser_03_NoSettings(t *testing.T) {
	m := setupMockEnvironment(t)
	capture := mocks.CaptureGraphRequests(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: mocks.LoadUnitTerraformConfig("no_settings.tf"), Check: checkSettings("false", "false")},
			{Config: mocks.LoadUnitTerraformConfig("no_settings.tf"), PlanOnly: true},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/03_no_settings.json")
	require.Empty(t, m.Patches)
}

// A configured setting that drifts in Graph is planned back.
func TestUnitResourceNetworkSecureEnterpriseBrowser_04_Drift(t *testing.T) {
	m := setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: mocks.LoadUnitTerraformConfig("both_settings.tf")},
			{
				PreConfig:          func() { m.SetEnabled(false, false) },
				Config:             mocks.LoadUnitTerraformConfig("both_settings.tf"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
			{Config: mocks.LoadUnitTerraformConfig("both_settings.tf"), Check: checkSettings("true", "false")},
		},
	})
	m.Lock()
	defer m.Unlock()
	require.Equal(t, map[string]any{"internetAccess": map[string]any{"isEnabled": true}}, m.Patches[len(m.Patches)-1])
}

// A failed PATCH on adopt fails the apply and records nothing in state.
func TestUnitResourceNetworkSecureEnterpriseBrowser_05_CreateError(t *testing.T) {
	setupErrorMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: mocks.LoadUnitTerraformConfig("both_settings.tf"), ExpectError: regexp.MustCompile(`Forbidden`)},
		},
	})
}

// A failed PATCH on update keeps the prior state, so the change is planned again.
func TestUnitResourceNetworkSecureEnterpriseBrowser_06_UpdateError(t *testing.T) {
	m := setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: mocks.LoadUnitTerraformConfig("both_settings.tf")},
			{
				PreConfig:   func() { m.RespondWith("PATCH", 403, "validate_error/error_403.json") },
				Config:      mocks.LoadUnitTerraformConfig("both_settings_updated.tf"),
				ExpectError: regexp.MustCompile(`Forbidden`),
			},
			{
				PreConfig: m.ClearOverrides,
				Config:    mocks.LoadUnitTerraformConfig("both_settings.tf"),
				PlanOnly:  true,
				Check:     checkSettings("true", "false"),
			},
			{
				Config:             mocks.LoadUnitTerraformConfig("both_settings_updated.tf"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: true,
			},
		},
	})
}

// A Graph error on refresh fails the plan instead of dropping the singleton from state.
func TestUnitResourceNetworkSecureEnterpriseBrowser_07_ReadErrorsPreserveState(t *testing.T) {
	for _, code := range []int{400, 401, 403, 404} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			m := setupMockEnvironment(t)
			fixture := "validate_error/error_" + strconv.Itoa(code) + ".json"
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{Config: mocks.LoadUnitTerraformConfig("both_settings.tf")},
					{
						PreConfig:   func() { m.RespondWith("GET", code, fixture) },
						Config:      mocks.LoadUnitTerraformConfig("both_settings.tf"),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(`.+`),
					},
					{
						PreConfig: m.ClearOverrides,
						Config:    mocks.LoadUnitTerraformConfig("both_settings.tf"),
						PlanOnly:  true,
					},
				},
			})
		})
	}
}

// A body without both settings fails the refresh and keeps the existing state.
func TestUnitResourceNetworkSecureEnterpriseBrowser_08_InvalidResponsePreservesState(t *testing.T) {
	for _, fixture := range []string{"empty", "null", "missing_private_access", "missing_is_enabled"} {
		t.Run(fixture, func(t *testing.T) {
			m := setupMockEnvironment(t)
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{Config: mocks.LoadUnitTerraformConfig("both_settings.tf")},
					{
						PreConfig: func() {
							m.RespondWith("GET", 200, "validate_get/get_secure_enterprise_browser_config_"+fixture+".json")
						},
						Config:      mocks.LoadUnitTerraformConfig("both_settings.tf"),
						PlanOnly:    true,
						ExpectError: regexp.MustCompile(`graph omitted internetAccess.isEnabled or privateAccess.isEnabled`),
					},
					{
						PreConfig: m.ClearOverrides,
						Config:    mocks.LoadUnitTerraformConfig("both_settings.tf"),
						PlanOnly:  true,
					},
				},
			})
		})
	}
}

// Import accepts only the fixed singleton id.
func TestUnitResourceNetworkSecureEnterpriseBrowser_09_ImportInvalidID(t *testing.T) {
	setupMockEnvironment(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:        mocks.LoadUnitTerraformConfig("both_settings.tf"),
				ResourceName:  resourceType + ".test",
				ImportState:   true,
				ImportStateId: "wrong",
				ExpectError:   regexp.MustCompile(`Invalid import ID`),
			},
		},
	})
}
