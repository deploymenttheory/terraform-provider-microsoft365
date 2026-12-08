package graphBetaConditionalAccessPolicy_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	conditionalAccessPolicyMocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/identity_and_access/graph_beta/conditional_access_policy/mocks"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/jarcoal/httpmock"
)

func setupMockEnvironment() (*mocks.Mocks, *conditionalAccessPolicyMocks.ConditionalAccessPolicyMock) {
	httpmock.Activate()
	mockClient := mocks.NewMocks()
	mockClient.AuthMocks.RegisterMocks()
	conditionalAccessPolicyMock := &conditionalAccessPolicyMocks.ConditionalAccessPolicyMock{}
	conditionalAccessPolicyMock.RegisterMocks()
	return mockClient, conditionalAccessPolicyMock
}

func setupErrorMockEnvironment() (*mocks.Mocks, *conditionalAccessPolicyMocks.ConditionalAccessPolicyMock) {
	httpmock.Activate()
	mockClient := mocks.NewMocks()
	mockClient.AuthMocks.RegisterMocks()
	conditionalAccessPolicyMock := &conditionalAccessPolicyMocks.ConditionalAccessPolicyMock{}
	conditionalAccessPolicyMock.RegisterErrorMocks()
	return mockClient, conditionalAccessPolicyMock
}

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test config " + filename + ": " + err.Error())
	}
	return config
}

// CAD001: macOS Device Compliance
func TestUnitResourceConditionalAccessPolicy_01_CAD001(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad001-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad001_macos_compliant").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad001_macos_compliant").Key("display_name").HasValue("CAD001-O365: Grant macOS access for All users when Modern Auth Clients and Compliant-v1.1"),
					check.That(resourceType+".cad001_macos_compliant").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Users - Exclude Guests
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("internalGuest"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationGuest"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationMember"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bDirectConnectUser"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("otherExternalUser"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("serviceProvider"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.users.exclude_guests_or_external_users.external_tenants.membership_kind").HasValue("all"),

					// Conditions - Applications
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad001_macos_compliant").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("macOS"),

					// Grant Controls
					check.That(resourceType+".cad001_macos_compliant").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad001_macos_compliant").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cad001_macos_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cad001_macos_compliant",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/01_cad001.json")
}

// CAD002: Windows Device Compliance
func TestUnitResourceConditionalAccessPolicy_02_CAD002(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad002-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad002_windows_compliant").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad002_windows_compliant").Key("display_name").HasValue("CAD002-O365: Grant Windows access for All users when Modern Auth Clients and Compliant-v1.1"),
					check.That(resourceType+".cad002_windows_compliant").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Users - Exclude Guests
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("internalGuest"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationGuest"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationMember"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bDirectConnectUser"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("otherExternalUser"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("serviceProvider"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.users.exclude_guests_or_external_users.external_tenants.membership_kind").HasValue("all"),

					// Conditions - Applications
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad002_windows_compliant").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("windows"),

					// Grant Controls
					check.That(resourceType+".cad002_windows_compliant").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad002_windows_compliant").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad002_windows_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad002_windows_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("domainJoinedDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cad002_windows_compliant",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/02_cad002.json")
}

// CAD003: iOS and Android Device Compliance or App Protection
func TestUnitResourceConditionalAccessPolicy_03_CAD003(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad003-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("display_name").HasValue("CAD003-O365: Grant iOS and Android access for All users when Modern Auth Clients and AppProPol or Compliant-v1.3"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Users - Exclude Guests
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("internalGuest"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationGuest"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationMember"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bDirectConnectUser"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("otherExternalUser"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("serviceProvider"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.users.exclude_guests_or_external_users.external_tenants.membership_kind").HasValue("all"),

					// Conditions - Applications
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.platforms.include_platforms.#").HasValue("2"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("android"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("iOS"),

					// Grant Controls
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad003_mobile_compliant_or_app_protection").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantApplication"),
				),
			},
			{
				ResourceName:      resourceType + ".cad003_mobile_compliant_or_app_protection",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/03_cad003.json")
}

// CAD004: Require MFA on Non-Compliant Devices via Browser
func TestUnitResourceConditionalAccessPolicy_04_CAD004(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad004-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("display_name").HasValue("CAD004-O365: Grant Require MFA for All users when Browser and Non-Compliant-v1.3"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Device Filter
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Grant Controls - Authentication Strength
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad004_browser_noncompliant_mfa").Key("grant_controls.authentication_strength.id").HasValue("00000000-0000-0000-0000-000000000002"),
				),
			},
			{
				ResourceName:      resourceType + ".cad004_browser_noncompliant_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/04_cad004.json")
}

// CAD005: Block Unsupported Device Platforms
func TestUnitResourceConditionalAccessPolicy_05_CAD005(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad005-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("display_name").HasValue("CAD005-O365: Block access for unsupported device platforms for All users when Modern Auth Clients-v1.1"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("all"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.exclude_platforms.#").HasValue("5"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.exclude_platforms.*").ContainsTypeSetElement("android"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.exclude_platforms.*").ContainsTypeSetElement("iOS"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.exclude_platforms.*").ContainsTypeSetElement("windows"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.exclude_platforms.*").ContainsTypeSetElement("macOS"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("conditions.platforms.exclude_platforms.*").ContainsTypeSetElement("linux"),

					// Grant Controls
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cad005_block_unsupported_platforms").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cad005_block_unsupported_platforms",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/05_cad005.json")
}

// CAD006: Block Downloads on Unmanaged Devices
func TestUnitResourceConditionalAccessPolicy_06_CAD006(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad006-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("display_name").HasValue("CAD006-O365: Session block download on unmanaged device for All users when Browser and Modern App Clients and Non-Compliant-v1.5"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Device Filter
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Session Controls
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("session_controls.application_enforced_restrictions.is_enabled").HasValue("true"),

					// Grant Controls (none: Graph stores no grant controls for a session-only policy)
					check.That(resourceType+".cad006_session_block_download_unmanaged").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cad006_session_block_download_unmanaged",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/06_cad006.json")
}

// CAD007: Sign-in Frequency for Mobile Apps on Non-Compliant Devices
func TestUnitResourceConditionalAccessPolicy_07_CAD007(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad007-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("display_name").HasValue("CAD007-O365: Session set Sign-in Frequency for Apps for All users when Modern Auth Clients and Non-Compliant-v1.2"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.platforms.include_platforms.#").HasValue("2"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("android"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("iOS"),

					// Conditions - Device Filter
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Session Controls - Sign-in Frequency
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("session_controls.sign_in_frequency.value").HasValue("7"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("session_controls.sign_in_frequency.type").HasValue("days"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("timeBased"),
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),

					// Grant Controls (none: Graph stores no grant controls for a session-only policy)
					check.That(resourceType+".cad007_mobile_signin_frequency").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cad007_mobile_signin_frequency",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/07_cad007.json")
}

// CAD008: Sign-in Frequency for Browser on Non-Compliant Devices
func TestUnitResourceConditionalAccessPolicy_08_CAD008(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad008-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad008_browser_signin_frequency").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("display_name").HasValue("CAD008-All: Session set Sign-in Frequency for All users when Browser and Non-Compliant-v1.1"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Device Filter
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Session Controls - Sign-in Frequency
					check.That(resourceType+".cad008_browser_signin_frequency").Key("session_controls.sign_in_frequency.value").HasValue("1"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("session_controls.sign_in_frequency.type").HasValue("days"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("timeBased"),
					check.That(resourceType+".cad008_browser_signin_frequency").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),

					// Grant Controls (none: Graph stores no grant controls for a session-only policy)
					check.That(resourceType+".cad008_browser_signin_frequency").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cad008_browser_signin_frequency",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/08_cad008.json")
}

// CAD009: Disable Browser Persistence on Non-Compliant Devices
func TestUnitResourceConditionalAccessPolicy_09_CAD009(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad009-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad009_disable_browser_persistence").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("display_name").HasValue("CAD009-All: Session disable browser persistence for All users when Browser and Non-Compliant-v1.2"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Device Filter
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Session Controls - Persistent Browser
					check.That(resourceType+".cad009_disable_browser_persistence").Key("session_controls.persistent_browser.mode").HasValue("never"),
					check.That(resourceType+".cad009_disable_browser_persistence").Key("session_controls.persistent_browser.is_enabled").HasValue("true"),

					// Grant Controls (none: Graph stores no grant controls for a session-only policy)
					check.That(resourceType+".cad009_disable_browser_persistence").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cad009_disable_browser_persistence",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/09_cad009.json")
}

// CAD010: Require MFA for Device Registration/Join
func TestUnitResourceConditionalAccessPolicy_10_CAD010(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad010-rjd.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad010_device_registration_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad010_device_registration_mfa").Key("display_name").HasValue("CAD010-RJD: Require MFA for device join or registration when Browser and Modern Auth Clients-v1.1"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Users
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications (User Actions)
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.applications.include_user_actions.#").HasValue("1"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("conditions.applications.include_user_actions.*").ContainsTypeSetElement("urn:user:registerdevice"),

					// Grant Controls
					check.That(resourceType+".cad010_device_registration_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cad010_device_registration_mfa").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
				),
			},
			{
				ResourceName:      resourceType + ".cad010_device_registration_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/10_cad010.json")
}

// CAD011: Linux Device Compliance
func TestUnitResourceConditionalAccessPolicy_11_CAD011(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad011-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad011_linux_compliant").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad011_linux_compliant").Key("display_name").HasValue("CAD011-O365: Grant Linux access for All users when Modern Auth Clients and Compliant-v1.0"),
					check.That(resourceType+".cad011_linux_compliant").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.exclude_users.#").HasValue("1"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.exclude_users.*").ContainsTypeSetElement("GuestsOrExternalUsers"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad011_linux_compliant").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("linux"),

					// Grant Controls
					check.That(resourceType+".cad011_linux_compliant").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad011_linux_compliant").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cad011_linux_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cad011_linux_compliant",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/11_cad011.json")
}

// CAD012: Admin Access on Compliant Devices
func TestUnitResourceConditionalAccessPolicy_12_CAD012(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad012-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad012_admin_compliant_access").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad012_admin_compliant_access").Key("display_name").HasValue("CAD012-All: Grant access for Admin users when Browser and Modern Auth Clients and Compliant-v1.1"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (includes 26 admin roles)
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.users.include_roles.#").HasValue("26"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cad012_admin_compliant_access").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad012_admin_compliant_access").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("domainJoinedDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cad012_admin_compliant_access",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/12_cad012.json")
}

// CAD013: Selected Apps - Compliant Device Requirement
func TestUnitResourceConditionalAccessPolicy_13_CAD013(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad013-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad013_selected_apps_compliant").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("display_name").HasValue("CAD013-Selected: Grant access for All users when Browser and Modern Auth Clients and Compliant-v1.0"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.users.exclude_groups.#").HasValue("2"),

					// Conditions - Applications (4 specific apps)
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.applications.include_applications.#").HasValue("4"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("a4f2693f-129c-4b96-982b-2c364b8314d7"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("499b84ac-1321-427f-aa17-267ca6975798"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("996def3d-b36c-4153-8607-a6fd3c01b89f"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("797f4846-ba00-4fd7-ba43-dac1f8f63013"),

					// Conditions - Platforms
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("all"),

					// Grant Controls
					check.That(resourceType+".cad013_selected_apps_compliant").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad013_selected_apps_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("domainJoinedDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cad013_selected_apps_compliant",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/13_cad013.json")
}

// CAD014: Edge App Protection on Windows
func TestUnitResourceConditionalAccessPolicy_14_CAD014(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad014-o365.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("display_name").HasValue("CAD014-O365: Require App Protection Policy for Edge on Windows for All users when Browser and Non-Compliant-v1.0"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.users.include_groups.#").HasValue("1"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.users.include_groups.*").ContainsTypeSetElement("77777777-7777-7777-7777-777777777777"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Platforms
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("windows"),

					// Conditions - Device Filter
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Grant Controls
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cad014_edge_app_protection_windows").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantApplication"),
				),
			},
			{
				ResourceName:      resourceType + ".cad014_edge_app_protection_windows",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/14_cad014.json")
}

// CAD015: Compliant Device for Windows and macOS Browser Access
func TestUnitResourceConditionalAccessPolicy_15_CAD015(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad015-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("display_name").HasValue("CAD015-All: Grant access for All users when Browser and Modern Auth Clients and Compliant on Windows and macOS-v1.0"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.users.include_groups.#").HasValue("1"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.users.include_groups.*").ContainsTypeSetElement("77777777-7777-7777-7777-777777777777"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Platforms
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.platforms.include_platforms.#").HasValue("2"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("windows"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("macOS"),

					// Grant Controls
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad015_windows_macos_browser_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("domainJoinedDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cad015_windows_macos_browser_compliant",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/15_cad015.json")
}

// CAD016: Token Protection for EXO/SPO/CloudPC on Windows
func TestUnitResourceConditionalAccessPolicy_16_CAD016(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad016-exo_spo_cloudpc.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad016_token_protection_windows").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad016_token_protection_windows").Key("display_name").HasValue("CAD016-EXO_SPO_CloudPC: Require token protection when Modern Auth Clients on Windows-v1.2"),
					check.That(resourceType+".cad016_token_protection_windows").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.include_groups.#").HasValue("1"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.include_groups.*").ContainsTypeSetElement("77777777-7777-7777-7777-777777777777"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Users - Exclude Guests
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("internalGuest"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationGuest"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationMember"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bDirectConnectUser"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("otherExternalUser"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("serviceProvider"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.users.exclude_guests_or_external_users.external_tenants.membership_kind").HasValue("all"),

					// Conditions - Applications (5 specific applications)
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.applications.include_applications.#").HasValue("5"),

					// Conditions - Platforms
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.platforms.include_platforms.#").HasValue("1"),
					check.That(resourceType+".cad016_token_protection_windows").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("windows"),

					// Grant Controls
					check.That(resourceType+".cad016_token_protection_windows").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad016_token_protection_windows").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cad016_token_protection_windows").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cad016_token_protection_windows",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/16_cad016.json")
}

// CAD017: Selected Apps - Mobile App Protection or Compliance
func TestUnitResourceConditionalAccessPolicy_17_CAD017(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad017-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("display_name").HasValue("CAD017-Selected: Grant iOS and Android access for All users when Modern Auth Clients and AppProPol or Compliant-v1.1"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.include_groups.#").HasValue("1"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.include_groups.*").ContainsTypeSetElement("77777777-7777-7777-7777-777777777777"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Users - Exclude Guests
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("internalGuest"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationGuest"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationMember"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bDirectConnectUser"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("otherExternalUser"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("serviceProvider"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.users.exclude_guests_or_external_users.external_tenants.membership_kind").HasValue("all"),

					// Conditions - Applications
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("None"),

					// Conditions - Platforms
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.platforms.include_platforms.#").HasValue("2"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("android"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("iOS"),

					// Grant Controls
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad017_selected_mobile_app_protection").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantApplication"),
				),
			},
			{
				ResourceName:      resourceType + ".cad017_selected_mobile_app_protection",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/17_cad017.json")
}

// CAD018: Cloud PC - Mobile App Protection or Compliance
func TestUnitResourceConditionalAccessPolicy_18_CAD018(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad018-cloudpc.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("display_name").HasValue("CAD018-CloudPC: Grant iOS and Android access for All users when Modern Auth Clients and AppProPol or Compliant-v1.0"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications (4 specific applications)
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.applications.include_applications.#").HasValue("4"),

					// Conditions - Platforms
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.platforms.include_platforms.#").HasValue("2"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("android"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("iOS"),

					// Grant Controls
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cad018_cloudpc_mobile_app_protection").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantApplication"),
				),
			},
			{
				ResourceName:      resourceType + ".cad018_cloudpc_mobile_app_protection",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/18_cad018.json")
}

// CAD019: Intune Enrollment - MFA and Sign-in Frequency
func TestUnitResourceConditionalAccessPolicy_19_CAD019(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cad019-intune.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("display_name").HasValue("CAD019-Intune: Require MFA and set sign-in frequency to every time-v1.0"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.users.exclude_groups.#").HasValue("2"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("22222222-2222-2222-2222-222222222222"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.users.exclude_groups.*").ContainsTypeSetElement("33333333-3333-3333-3333-333333333333"),

					// Conditions - Applications (1 specific application - Intune)
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),

					// Grant Controls - Authentication Strength
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("grant_controls.authentication_strength.id").HasValue("00000000-0000-0000-0000-000000000002"),

					// Session Controls - Sign-in Frequency
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTime"),
					check.That(resourceType+".cad019_intune_enrollment_mfa").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),
				),
			},
			{
				ResourceName:      resourceType + ".cad019_intune_enrollment_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/19_cad019.json")
}

// CAL001: Block Specified Locations
func TestUnitResourceConditionalAccessPolicy_20_CAL001(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cal001-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cal001_block_locations").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cal001_block_locations").Key("display_name").HasValue("CAL001-All: Block specified locations for All users when Browser and Modern Auth Clients-v1.1"),
					check.That(resourceType+".cal001_block_locations").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cal001_block_locations").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cal001_block_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cal001_block_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cal001_block_locations").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cal001_block_locations").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cal001_block_locations").Key("conditions.users.exclude_groups.#").HasValue("2"),

					// Conditions - Applications
					check.That(resourceType+".cal001_block_locations").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cal001_block_locations").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Locations (deduplicated to 1)
					check.That(resourceType+".cal001_block_locations").Key("conditions.locations.include_locations.#").HasValue("1"),

					// Grant Controls
					check.That(resourceType+".cal001_block_locations").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cal001_block_locations").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cal001_block_locations").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cal001_block_locations",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/20_cal001.json")
}

// CAL002: MFA Registration from Trusted Locations Only
func TestUnitResourceConditionalAccessPolicy_21_CAL002(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cal002-rsi.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("display_name").HasValue("CAL002-RSI: Require MFA registration from trusted locations only for All users when Browser and Modern Auth Clients-v1.4"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Users
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications (User Actions)
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.applications.include_user_actions.#").HasValue("1"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.applications.include_user_actions.*").ContainsTypeSetElement("urn:user:registersecurityinfo"),

					// Conditions - Locations
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.locations.include_locations.#").HasValue("1"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.locations.include_locations.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.locations.exclude_locations.#").HasValue("1"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("conditions.locations.exclude_locations.*").ContainsTypeSetElement("AllTrusted"),

					// Grant Controls
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cal002_mfa_registration_trusted_locations").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cal002_mfa_registration_trusted_locations",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/21_cal002.json")
}

// CAL003: Block Service Accounts from Non-Trusted Locations
func TestUnitResourceConditionalAccessPolicy_22_CAL003(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cal003-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("display_name").HasValue("CAL003-All: Block Access for Specified Service Accounts except from Provided Trusted Locations when Browser and Modern Auth Clients-v1.1"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.users.include_users.*").ContainsTypeSetElement("None"),

					// Conditions - Applications
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Locations
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.locations.include_locations.#").HasValue("1"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.locations.include_locations.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.locations.exclude_locations.#").HasValue("1"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("conditions.locations.exclude_locations.*").ContainsTypeSetElement("AllTrusted"),

					// Grant Controls
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cal003_block_service_accounts_untrusted").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cal003_block_service_accounts_untrusted",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/22_cal003.json")
}

// CAL004: Block Admin Access from Non-Trusted Locations
func TestUnitResourceConditionalAccessPolicy_23_CAL004(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cal004-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("display_name").HasValue("CAL004-All: Block access for Admins from non-trusted locations when Browser and Modern Auth Clients-v1.2"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (26 unique admin roles)
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.users.include_roles.#").HasValue("26"),

					// Conditions - Applications
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Locations
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.locations.include_locations.#").HasValue("1"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.locations.include_locations.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.locations.exclude_locations.#").HasValue("1"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("conditions.locations.exclude_locations.*").ContainsTypeSetElement("AllTrusted"),

					// Grant Controls
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cal004_block_admin_untrusted_locations").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cal004_block_admin_untrusted_locations",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/23_cal004.json")
}

// CAL005: Less-Trusted Locations Require Compliance
func TestUnitResourceConditionalAccessPolicy_24_CAL005(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cal005-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("display_name").HasValue("CAL005-Selected: Grant access for All users on less-trusted locations when Browser and Modern Auth Clients and Compliant-v1.0"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.applications.exclude_applications.#").HasValue("1"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.applications.exclude_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Locations (deduplicated to 1)
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("conditions.locations.include_locations.#").HasValue("1"),

					// Grant Controls
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("compliantDevice"),
					check.That(resourceType+".cal005_less_trusted_locations_compliant").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("domainJoinedDevice"),
				),
			},
			{
				ResourceName:      resourceType + ".cal005_less_trusted_locations_compliant",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/24_cal005.json")
}

// CAL006: Allow Access Only from Specified Locations
func TestUnitResourceConditionalAccessPolicy_25_CAL006(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cal006-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("display_name").HasValue("CAL006-All: Only Allow Access from specified locations for specific accounts when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.users.include_groups.#").HasValue("1"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.users.include_groups.*").ContainsTypeSetElement("77777777-7777-7777-7777-777777777777"),

					// Conditions - Applications
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Locations
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.locations.include_locations.#").HasValue("1"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.locations.include_locations.*").ContainsTypeSetElement("All"),
					// Exclude locations deduplicated to 1
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("conditions.locations.exclude_locations.#").HasValue("1"),

					// Grant Controls
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cal006_allow_only_specified_locations").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cal006_allow_only_specified_locations",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/25_cal006.json")
}

// CAP001: Block Legacy Authentication
func TestUnitResourceConditionalAccessPolicy_26_CAP001(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cap001-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cap001_block_legacy_auth").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cap001_block_legacy_auth").Key("display_name").HasValue("CAP001-All: Block Legacy Authentication for All users when OtherClients-v1.0"),
					check.That(resourceType+".cap001_block_legacy_auth").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cap001_block_legacy_auth").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cap001_block_legacy_auth").Key("conditions.client_app_types.*").ContainsTypeSetElement("other"),

					// Conditions - Users
					check.That(resourceType+".cap001_block_legacy_auth").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cap001_block_legacy_auth").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cap001_block_legacy_auth").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cap001_block_legacy_auth").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cap001_block_legacy_auth").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cap001_block_legacy_auth").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cap001_block_legacy_auth").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cap001_block_legacy_auth",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/26_cap001.json")
}

// CAP002: Block Exchange ActiveSync
func TestUnitResourceConditionalAccessPolicy_27_CAP002(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cap002-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cap002_block_exchange_activesync").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("display_name").HasValue("CAP002-All: Block Exchange ActiveSync Clients for All users-v1.1"),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cap002_block_exchange_activesync").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("conditions.client_app_types.*").ContainsTypeSetElement("exchangeActiveSync"),

					// Conditions - Users
					check.That(resourceType+".cap002_block_exchange_activesync").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cap002_block_exchange_activesync").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cap002_block_exchange_activesync").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cap002_block_exchange_activesync").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cap002_block_exchange_activesync",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/27_cap002.json")
}

// CAP003: Block Device Code Flow
func TestUnitResourceConditionalAccessPolicy_28_CAP003(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cap003-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cap003_block_device_code_flow").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cap003_block_device_code_flow").Key("display_name").HasValue("CAP003-All: Block device code authentication flow-v1.0"),
					check.That(resourceType+".cap003_block_device_code_flow").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Users
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Authentication Flows
					check.That(resourceType+".cap003_block_device_code_flow").Key("conditions.authentication_flows.transfer_methods").HasValue("deviceCodeFlow"),

					// Grant Controls
					check.That(resourceType+".cap003_block_device_code_flow").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cap003_block_device_code_flow").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cap003_block_device_code_flow").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cap003_block_device_code_flow",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/28_cap003.json")
}

// CAP004: Block Authentication Transfer
func TestUnitResourceConditionalAccessPolicy_29_CAP004(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cap004-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cap004_block_auth_transfer").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cap004_block_auth_transfer").Key("display_name").HasValue("CAP004-All: Block authentication transfer-v1.0"),
					check.That(resourceType+".cap004_block_auth_transfer").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Users
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Authentication Flows
					check.That(resourceType+".cap004_block_auth_transfer").Key("conditions.authentication_flows.transfer_methods").HasValue("authenticationTransfer"),

					// Grant Controls
					check.That(resourceType+".cap004_block_auth_transfer").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cap004_block_auth_transfer").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cap004_block_auth_transfer").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cap004_block_auth_transfer",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/29_cap004.json")
}

// CAU001: Require MFA for Guest Users
func TestUnitResourceConditionalAccessPolicy_30_CAU001(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau001-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau001_guest_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau001_guest_mfa").Key("display_name").HasValue("CAU001-All: Grant Require MFA for guests when Browser and Modern Auth Clients-v1.1"),
					check.That(resourceType+".cau001_guest_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau001_guest_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau001_guest_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau001_guest_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (include_guests_or_external_users)
					check.That(resourceType+".cau001_guest_mfa").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),

					// Conditions - Applications
					check.That(resourceType+".cau001_guest_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau001_guest_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cau001_guest_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau001_guest_mfa").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau001_guest_mfa").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
				),
			},
			{
				ResourceName:      resourceType + ".cau001_guest_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/30_cau001.json")
}

// CAU001A: Require MFA for Guests - Windows Azure AD
func TestUnitResourceConditionalAccessPolicy_31_CAU001A(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau001a-windows_azure_active_directory.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("display_name").HasValue("CAU001A-Windows Azure Active Directory: Grant Require MFA for guests when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (include_guests_or_external_users)
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),

					// Conditions - Applications (deduplicated to 1)
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("conditions.applications.include_applications.#").HasValue("1"),

					// Grant Controls
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau001a_guest_mfa_azure_ad").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
				),
			},
			{
				ResourceName:      resourceType + ".cau001a_guest_mfa_azure_ad",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/31_cau001a.json")
}

// CAU002: Require MFA for All Users
func TestUnitResourceConditionalAccessPolicy_32_CAU002(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau002-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau002_all_users_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau002_all_users_mfa").Key("display_name").HasValue("CAU002-All: Grant Require MFA for All users when Browser and Modern Auth Clients-v1.5"),
					check.That(resourceType+".cau002_all_users_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (23 unique exclude_roles)
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.users.exclude_roles.#").HasValue("23"),

					// Conditions - Applications
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau002_all_users_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls - Authentication Strength
					check.That(resourceType+".cau002_all_users_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau002_all_users_mfa").Key("grant_controls.authentication_strength.id").HasValue("00000000-0000-0000-0000-000000000002"),
				),
			},
			{
				ResourceName:      resourceType + ".cau002_all_users_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/32_cau002.json")
}

// CAU003: Block Unapproved Apps for Guests
func TestUnitResourceConditionalAccessPolicy_33_CAU003(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau003-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("display_name").HasValue("CAU003-Selected: Block unapproved apps for guests when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (include_guests_or_external_users)
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.#").HasValue("6"),

					// Conditions - Applications (deduplicated to 1)
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("conditions.applications.include_applications.#").HasValue("1"),

					// Grant Controls
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau003_block_unapproved_apps_guests").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cau003_block_unapproved_apps_guests",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/33_cau003.json")
}

// CAU004: Route Through Microsoft Defender for Cloud Apps
func TestUnitResourceConditionalAccessPolicy_34_CAU004(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau004-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau004_mdca_route").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau004_mdca_route").Key("display_name").HasValue("CAU004-Selected: Session route through MDCA for All users when Browser on Non-Compliant-v1.2"),
					check.That(resourceType+".cau004_mdca_route").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau004_mdca_route").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cau004_mdca_route").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users
					check.That(resourceType+".cau004_mdca_route").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau004_mdca_route").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cau004_mdca_route").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau004_mdca_route").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("Office365"),

					// Conditions - Devices (device_filter)
					check.That(resourceType+".cau004_mdca_route").Key("conditions.devices.device_filter.mode").HasValue("exclude"),
					check.That(resourceType+".cau004_mdca_route").Key("conditions.devices.device_filter.rule").HasValue("device.isCompliant -eq True -or device.trustType -eq \"ServerAD\""),

					// Session Controls
					check.That(resourceType+".cau004_mdca_route").Key("session_controls.cloud_app_security.cloud_app_security_type").HasValue("mcasConfigured"),
					check.That(resourceType+".cau004_mdca_route").Key("session_controls.cloud_app_security.is_enabled").HasValue("true"),
				),
			},
			{
				ResourceName:      resourceType + ".cau004_mdca_route",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/34_cau004.json")
}

// CAU006: MFA for Medium/High Sign-in Risk
func TestUnitResourceConditionalAccessPolicy_35_CAU006(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau006-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau006_signin_risk_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("display_name").HasValue("CAU006-All: Grant access for Medium and High Risk Sign-in for All Users when Browser and Modern Auth Clients require MFA-v1.4"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Risk Levels
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.sign_in_risk_levels.#").HasValue("2"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.sign_in_risk_levels.*").ContainsTypeSetElement("high"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.sign_in_risk_levels.*").ContainsTypeSetElement("medium"),

					// Conditions - Users
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cau006_signin_risk_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),

					// Session Controls
					check.That(resourceType+".cau006_signin_risk_mfa").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTime"),
					check.That(resourceType+".cau006_signin_risk_mfa").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),
				),
			},
			{
				ResourceName:      resourceType + ".cau006_signin_risk_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/35_cau006.json")
}

// CAU007: Password Change for Medium/High User Risk
func TestUnitResourceConditionalAccessPolicy_36_CAU007(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau007-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau007_user_risk_password_change").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau007_user_risk_password_change").Key("display_name").HasValue("CAU007-All: Grant access for Medium and High Risk Users for All Users when Browser and Modern Auth Clients require PWD reset-v1.3"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Risk Levels
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.user_risk_levels.#").HasValue("2"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.user_risk_levels.*").ContainsTypeSetElement("high"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.user_risk_levels.*").ContainsTypeSetElement("medium"),

					// Conditions - Users
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls (AND operator with mfa + passwordChange)
					check.That(resourceType+".cau007_user_risk_password_change").Key("grant_controls.operator").HasValue("AND"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("passwordChange"),

					// Session Controls
					check.That(resourceType+".cau007_user_risk_password_change").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTime"),
					check.That(resourceType+".cau007_user_risk_password_change").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),
				),
			},
			{
				ResourceName:      resourceType + ".cau007_user_risk_password_change",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/36_cau007.json")
}

// CAU008: Phishing-Resistant MFA for Admins
func TestUnitResourceConditionalAccessPolicy_37_CAU008(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau008-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("display_name").HasValue("CAU008-All: Grant Require Phishing Resistant MFA for Admins when Browser and Modern Auth Clients-v1.4"),
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (26 unique include_roles)
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("conditions.users.include_roles.#").HasValue("26"),

					// Conditions - Applications
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls - Authentication Strength (phishing_resistant_mfa)
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau008_admin_phishing_resistant_mfa").Key("grant_controls.authentication_strength.id").HasValue("00000000-0000-0000-0000-000000000004"),
				),
			},
			{
				ResourceName:      resourceType + ".cau008_admin_phishing_resistant_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/37_cau008.json")
}

// CAU009: Require MFA for Admin Portals
func TestUnitResourceConditionalAccessPolicy_38_CAU009(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau009-management.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau009_admin_portals_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("display_name").HasValue("CAU009-Management: Grant Require MFA for Admin Portals for All Users when Browser and Modern Auth Clients-v1.2"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications (deduplicated to 2)
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.applications.include_applications.#").HasValue("2"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("MicrosoftAdminPortals"),

					// Grant Controls
					check.That(resourceType+".cau009_admin_portals_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau009_admin_portals_mfa").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
				),
			},
			{
				ResourceName:      resourceType + ".cau009_admin_portals_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/38_cau009.json")
}

// CAU010: Require Terms of Use
func TestUnitResourceConditionalAccessPolicy_39_CAU010(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau010-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau010_terms_of_use").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau010_terms_of_use").Key("display_name").HasValue("CAU010-All: Grant Require ToU for All Users when Browser and Modern Auth Clients-v1.2"),
					check.That(resourceType+".cau010_terms_of_use").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau010_terms_of_use").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls - Terms of Use
					check.That(resourceType+".cau010_terms_of_use").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau010_terms_of_use").Key("grant_controls.terms_of_use.#").HasValue("1"),
				),
			},
			{
				ResourceName:      resourceType + ".cau010_terms_of_use",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/39_cau010.json")
}

// CAU011: Block Unlicensed Users
func TestUnitResourceConditionalAccessPolicy_40_CAU011(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau011-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau011_block_unlicensed").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau011_block_unlicensed").Key("display_name").HasValue("CAU011-All: Block access for All users except licensed when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau011_block_unlicensed").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.users.exclude_users.#").HasValue("1"),
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.users.exclude_users.*").ContainsTypeSetElement("GuestsOrExternalUsers"),

					// Conditions - Applications
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau011_block_unlicensed").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cau011_block_unlicensed").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau011_block_unlicensed").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau011_block_unlicensed").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cau011_block_unlicensed",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/40_cau011.json")
}

// CAU012: Security Info Registration with TAP
func TestUnitResourceConditionalAccessPolicy_41_CAU012(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau012-rsi.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau012_security_info_registration_tap").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("display_name").HasValue("CAU012-RSI: Combined Security Info Registration with TAP-v1.1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Users
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.users.include_users.*").ContainsTypeSetElement("All"),

					// Conditions - Applications (User Action)
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.applications.include_user_actions.#").HasValue("1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.applications.include_user_actions.*").ContainsTypeSetElement("urn:user:registersecurityinfo"),

					// Conditions - Locations
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.locations.include_locations.#").HasValue("1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.locations.include_locations.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.locations.exclude_locations.#").HasValue("1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("conditions.locations.exclude_locations.*").ContainsTypeSetElement("AllTrusted"),

					// Grant Controls
					check.That(resourceType+".cau012_security_info_registration_tap").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),

					// Session Controls - Sign-in Frequency
					check.That(resourceType+".cau012_security_info_registration_tap").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cau012_security_info_registration_tap").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTime"),
				),
			},
			{
				ResourceName:      resourceType + ".cau012_security_info_registration_tap",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/41_cau012.json")
}

// CAU013: Phishing-Resistant MFA for All Users
func TestUnitResourceConditionalAccessPolicy_42_CAU013(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau013-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("display_name").HasValue("CAU013-All: Grant Require phishing resistant MFA for All users when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("conditions.users.include_groups.#").HasValue("1"),

					// Conditions - Applications
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls - Authentication Strength (phishing_resistant_mfa)
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau013_all_users_phishing_resistant_mfa").Key("grant_controls.authentication_strength.id").HasValue("00000000-0000-0000-0000-000000000004"),
				),
			},
			{
				ResourceName:      resourceType + ".cau013_all_users_phishing_resistant_mfa",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/42_cau013.json")
}

// CAU014: Block Managed Identity with Medium/High Sign-in Risk
func TestUnitResourceConditionalAccessPolicy_43_CAU014(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau014-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("display_name").HasValue("CAU014-All: Block Managed Identity when Sign in Risk is Medium or High-v1.0"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.client_app_types.*").ContainsTypeSetElement("all"),

					// Conditions - Service Principal Risk Levels
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.service_principal_risk_levels.#").HasValue("2"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.service_principal_risk_levels.*").ContainsTypeSetElement("high"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.service_principal_risk_levels.*").ContainsTypeSetElement("medium"),

					// Conditions - Users
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.users.include_users.#").HasValue("1"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.users.include_users.*").ContainsTypeSetElement("None"),

					// Conditions - Applications
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Conditions - Client Applications
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.client_applications.include_service_principals.#").HasValue("1"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.client_applications.include_service_principals.*").ContainsTypeSetElement("14ddb4bd-2aee-4603-86d2-467e438cda0a"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.client_applications.include_agent_id_service_principals.#").HasValue("0"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("conditions.client_applications.exclude_agent_id_service_principals.#").HasValue("0"),

					// Grant Controls
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau014_block_managed_identity_risk").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cau014_block_managed_identity_risk",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/43_cau014.json")
}

// CAU015: Block High Sign-in Risk
func TestUnitResourceConditionalAccessPolicy_44_CAU015(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau015-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau015_block_high_signin_risk").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("display_name").HasValue("CAU015-All: Block access for High Risk Sign-in for All Users when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Sign-in Risk Levels
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.sign_in_risk_levels.#").HasValue("1"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.sign_in_risk_levels.*").ContainsTypeSetElement("high"),

					// Conditions - Users
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.users.include_groups.#").HasValue("1"),

					// Conditions - Applications
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cau015_block_high_signin_risk").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau015_block_high_signin_risk").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cau015_block_high_signin_risk",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/44_cau015.json")
}

// CAU016: Block High User Risk
func TestUnitResourceConditionalAccessPolicy_45_CAU016(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau016-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau016_block_high_user_risk").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau016_block_high_user_risk").Key("display_name").HasValue("CAU016-All: Block access for High Risk Users for All Users when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - User Risk Levels
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.user_risk_levels.#").HasValue("1"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.user_risk_levels.*").ContainsTypeSetElement("high"),

					// Conditions - Users
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.users.include_groups.#").HasValue("1"),

					// Conditions - Applications
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Grant Controls
					check.That(resourceType+".cau016_block_high_user_risk").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau016_block_high_user_risk").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cau016_block_high_user_risk",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/45_cau016.json")
}

// CAU017: Admin Sign-in Frequency
func TestUnitResourceConditionalAccessPolicy_46_CAU017(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau017-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau017_admin_signin_frequency").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("display_name").HasValue("CAU017-All: Session set Sign-in Frequency for Admins when Browser-v1.0"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau017_admin_signin_frequency").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users (26 unique include_roles)
					check.That(resourceType+".cau017_admin_signin_frequency").Key("conditions.users.include_roles.#").HasValue("26"),

					// Conditions - Applications
					check.That(resourceType+".cau017_admin_signin_frequency").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Session Controls - Sign-in Frequency
					check.That(resourceType+".cau017_admin_signin_frequency").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("timeBased"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("session_controls.sign_in_frequency.value").HasValue("10"),
					check.That(resourceType+".cau017_admin_signin_frequency").Key("session_controls.sign_in_frequency.type").HasValue("hours"),

					// Grant Controls (none: Graph stores no grant controls for a session-only policy)
					check.That(resourceType+".cau017_admin_signin_frequency").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cau017_admin_signin_frequency",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/46_cau017.json")
}

// CAU018: Disable Browser Persistence for Admins
func TestUnitResourceConditionalAccessPolicy_47_CAU018(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau018-all.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("display_name").HasValue("CAU018-All: Session disable browser persistence for Admins when Browser-v1.0"),
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("conditions.client_app_types.#").HasValue("1"),
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),

					// Conditions - Users (25 unique include_roles)
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("conditions.users.include_roles.#").HasValue("25"),

					// Conditions - Applications
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),

					// Session Controls - Persistent Browser
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("session_controls.persistent_browser.is_enabled").HasValue("true"),
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("session_controls.persistent_browser.mode").HasValue("never"),

					// Grant Controls (none: Graph stores no grant controls for a session-only policy)
					check.That(resourceType+".cau018_admin_disable_browser_persistence").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cau018_admin_disable_browser_persistence",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/47_cau018.json")
}

// CAU019: Allow Only Approved Apps for Guests
func TestUnitResourceConditionalAccessPolicy_48_CAU019(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau019-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("display_name").HasValue("CAU019-Selected: Only allow approved apps for guests when Browser and Modern Auth Clients-v1.0"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("state").HasValue("enabledForReportingButNotEnforced"),

					// Conditions - Client App Types
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.client_app_types.#").HasValue("2"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.client_app_types.*").ContainsTypeSetElement("browser"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.client_app_types.*").ContainsTypeSetElement("mobileAppsAndDesktopClients"),

					// Conditions - Users (include guests)
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.#").HasValue("5"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("internalGuest"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationGuest"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bCollaborationMember"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("b2bDirectConnectUser"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.users.include_guests_or_external_users.guest_or_external_user_types.*").ContainsTypeSetElement("otherExternalUser"),

					// Conditions - Applications (All apps except 10 approved ones)
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.applications.include_applications.#").HasValue("1"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("All"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("conditions.applications.exclude_applications.#").HasValue("10"),

					// Grant Controls
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("grant_controls.built_in_controls.#").HasValue("1"),
					check.That(resourceType+".cau019_allow_only_approved_apps_guests").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("block"),
				),
			},
			{
				ResourceName:      resourceType + ".cau019_allow_only_approved_apps_guests",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/48_cau019.json")
}

// CAU021: Sign-in Every Time Strict for Private Access Apps
func TestUnitResourceConditionalAccessPolicy_49_CAU021(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_cau021-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("id").MatchesRegex(regexp.MustCompile(`^[0-9a-fA-F-]+$`)),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("state").HasValue("disabled"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("grant_controls.operator").DoesNotExist(),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("conditions.applications.include_applications.*").ContainsTypeSetElement("55555555-5555-5555-5555-555555555555"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("conditions.platforms.include_platforms.*").ContainsTypeSetElement("windows"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("session_controls.sign_in_frequency.authentication_type").HasValue("primaryAndSecondaryAuthentication"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTimeStrict"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("session_controls.sign_in_frequency.is_enabled").HasValue("true"),
				),
			},
			{
				Config: cau021Config(`grant_controls = { operator = "AND", built_in_controls = ["mfa", "compliantDevice"] }`, "everyTime"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("grant_controls.operator").HasValue("AND"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("grant_controls.built_in_controls.#").HasValue("2"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTime"),
				),
			},
			{
				Config: cau021Config(`grant_controls = { operator = "OR", built_in_controls = ["mfa"] }`, "everyTimeStrict"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("session_controls.sign_in_frequency.frequency_interval").HasValue("everyTimeStrict"),
				),
			},
			{
				// Removing the block must clear session controls in Graph.
				Config: withoutSessionControls(cau021Config(`grant_controls = { operator = "OR", built_in_controls = ["mfa"] }`, "everyTimeStrict")),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
					check.That(resourceType+".cau021_private_access_sign_in_every_time").Key("session_controls.sign_in_frequency.frequency_interval").DoesNotExist(),
				),
			},
			{
				// Removing the block must clear grant controls in Graph.
				Config: loadUnitTestTerraform("resource_cau021-selected.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType + ".cau021_private_access_sign_in_every_time").Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				ResourceName:      resourceType + ".cau021_private_access_sign_in_every_time",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/49_cau021.json")
}

// Grant controls lifecycle: session-only, then a grant control added, then the block removed. Graph stores a grant
// with no control as null, so every step must plan clean and import clean.
func TestUnitResourceConditionalAccessPolicy_50_GrantControlsLifecycle(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	resourceName := resourceType + ".cau021_private_access_sign_in_every_time"
	sessionOnly := loadUnitTestTerraform("resource_cau021-selected.tf")
	withMFA := cau021Config(`grant_controls = { operator = "OR", built_in_controls = ["mfa"] }`, "everyTimeStrict")

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: sessionOnly,
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				Config:            sessionOnly,
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: withMFA,
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("grant_controls.operator").HasValue("OR"),
					check.That(resourceName).Key("grant_controls.built_in_controls.*").ContainsTypeSetElement("mfa"),
				),
			},
			{
				Config:            withMFA,
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: sessionOnly,
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceName).Key("grant_controls.operator").DoesNotExist(),
				),
			},
			{
				Config:            sessionOnly,
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/50_grantcontrolslifecycle.json")
}

// A grant_controls block that sets no control is rejected at plan, because Graph would store it as nothing.
func TestUnitResourceConditionalAccessPolicy_51_EmptyGrantControlsRejected(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	_, conditionalAccessPolicyMock := setupMockEnvironment()
	capture := mocks.CaptureGraphRequests(t)
	defer httpmock.DeactivateAndReset()
	defer conditionalAccessPolicyMock.CleanupMockState()

	expectedError := regexp.MustCompile(`grant_controls sets no control`)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      cau021Config(`grant_controls = { operator = "OR" }`, "everyTimeStrict"),
				ExpectError: expectedError,
			},
			{
				Config:      cau021Config(`grant_controls = { operator = "OR", built_in_controls = [] }`, "everyTimeStrict"),
				ExpectError: expectedError,
			},
		},
	})
	capture.AssertMatchesFixture(t, "tests/requests/51_emptygrantcontrolsrejected.json")
}

// cau021Config adds a grant_controls block and sets frequency_interval on the CAU021 config.
func cau021Config(grantControls, frequencyInterval string) string {
	config := loadUnitTestTerraform("resource_cau021-selected.tf")
	config = strings.Replace(config, "  session_controls = {", "  "+grantControls+"\n\n  session_controls = {", 1)
	return strings.Replace(config, `"everyTimeStrict"`, `"`+frequencyInterval+`"`, 1)
}

// withoutSessionControls drops the trailing session_controls block from a policy config.
func withoutSessionControls(config string) string {
	return config[:strings.Index(config, "  session_controls = {")] + "}\n"
}
