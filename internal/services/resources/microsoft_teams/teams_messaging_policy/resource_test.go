package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy_test

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/jarcoal/httpmock"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/acceptance/check"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/helpers"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/mocks"
	teamsmessagingpolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_messaging_policy"
	policymocks "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_messaging_policy/mocks"
)

const resourceType = teamsmessagingpolicy.ResourceName

func loadUnitTestTerraform(filename string) string {
	config, err := helpers.ParseHCLFile("tests/terraform/unit/" + filename)
	if err != nil {
		panic("failed to load unit test configuration " + filename + ": " + err.Error())
	}
	return config
}

func TestUnitResourceTeamsMessagingPolicy_01_MinimalToMaximalToMinimal(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsMessagingPolicyMock{}
	policyMock.RegisterMocks()
	capture := mocks.CaptureTeamsRequests(t)
	defer httpmock.DeactivateAndReset()
	defer policyMock.CleanupMockState()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("allow_giphy").Exists(),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_maximal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("description").HasValue("Terraform maximal messaging policy"),
					check.That(resourceType+".test").Key("allow_url_previews").HasValue("true"),
					check.That(resourceType+".test").Key("allow_owner_delete_message").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_edit_message").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_delete_message").HasValue("true"),
					check.That(resourceType+".test").Key("users_can_delete_bot_messages").HasValue("false"),
					check.That(resourceType+".test").Key("allow_user_delete_chat").HasValue("true"),
					check.That(resourceType+".test").Key("allow_user_chat").HasValue("true"),
					check.That(resourceType+".test").Key("allow_remove_user").HasValue("true"),
					check.That(resourceType+".test").Key("allow_giphy").HasValue("false"),
					check.That(resourceType+".test").Key("giphy_rating_type").HasValue("Moderate"),
					check.That(resourceType+".test").Key("allow_giphy_display").HasValue("true"),
					check.That(resourceType+".test").Key("allow_paste_internet_image").HasValue("true"),
					check.That(resourceType+".test").Key("allow_memes").HasValue("true"),
					check.That(resourceType+".test").Key("allow_immersive_reader").HasValue("true"),
					check.That(resourceType+".test").Key("allow_stickers").HasValue("true"),
					check.That(resourceType+".test").Key("allow_user_translation").HasValue("true"),
					check.That(resourceType+".test").Key("read_receipts_enabled_type").HasValue("UserPreference"),
					check.That(resourceType+".test").Key("allow_priority_messages").HasValue("true"),
					check.That(resourceType+".test").Key("allow_smart_reply").HasValue("true"),
					check.That(resourceType+".test").Key("allow_smart_compose").HasValue("true"),
					check.That(resourceType+".test").Key("channels_in_chat_list_enabled_type").HasValue("DisabledUserOverride"),
					check.That(resourceType+".test").Key("audio_message_enabled_type").HasValue("ChatsAndChannels"),
					check.That(resourceType+".test").Key("chat_permission_role").HasValue("Restricted"),
					check.That(resourceType+".test").Key("allow_full_chat_permission_user_to_delete_any_message").HasValue("false"),
					check.That(resourceType+".test").Key("allow_fluid_collaborate").HasValue("false"),
					check.That(resourceType+".test").Key("allow_video_messages").HasValue("true"),
					check.That(resourceType+".test").Key("allow_communication_compliance_end_user_reporting").HasValue("true"),
					check.That(resourceType+".test").Key("allow_chat_with_group").HasValue("true"),
					check.That(resourceType+".test").Key("allow_security_end_user_reporting").HasValue("true"),
					check.That(resourceType+".test").Key("in_organization_chat_control").HasValue("BlockingDisallowed"),
					check.That(resourceType+".test").Key("allow_group_chat_join_links").HasValue("true"),
					check.That(resourceType+".test").Key("create_custom_emojis").HasValue("true"),
					check.That(resourceType+".test").Key("use_b2b_invites_to_add_external_users").HasValue("true"),
					check.That(resourceType+".test").Key("allow_proactive_summaries").HasValue("true"),
					check.That(resourceType+".test").Key("delete_custom_emojis").HasValue("false"),
					check.That(resourceType+".test").Key("auto_share_files_in_external_chats").HasValue("Enabled"),
					check.That(resourceType+".test").Key("designer_for_backgrounds_and_images").HasValue("Enabled"),
					check.That(resourceType+".test").Key("allow_custom_group_chat_avatars").HasValue("true"),
					check.That(resourceType+".test").Key("timeouts.read").HasValue("45s"),
				),
			},
			{
				Config: loadUnitTestTerraform("resource_minimal.tf"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply:             []plancheck.PlanCheck{plancheck.ExpectResourceAction(resourceType+".test", plancheck.ResourceActionUpdate)},
					PostApplyPostRefresh: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				Check: resource.ComposeTestCheckFunc(
					check.That(resourceType+".test").Key("id").HasValue("Tag:fixture-policy"),
					check.That(resourceType+".test").Key("description").HasValue("Terraform maximal messaging policy"),
					check.That(resourceType+".test").Key("allow_user_edit_message").HasValue("false"),
					check.That(resourceType+".test").Key("allow_giphy").HasValue("false"),
					check.That(resourceType+".test").Key("timeouts.read").DoesNotExist(),
				),
			},
			{
				ResourceName:            resourceType + ".test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"timeouts"},
			},
		},
	})

	capture.AssertMatchesFixture(t, "tests/requests/01_minimal_to_maximal_to_minimal.json")
}

func TestUnitResourceTeamsMessagingPolicy_02_ForbiddenCreate(t *testing.T) {
	mocks.SetupUnitTestEnvironment(t)
	httpmock.Activate()
	mocks.NewMocks().AuthMocks.RegisterMocks()
	policyMock := &policymocks.TeamsMessagingPolicyMock{}
	policyMock.RegisterErrorMocks()
	defer httpmock.DeactivateAndReset()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testUnitTestProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      loadUnitTestTerraform("resource_minimal.tf"),
				ExpectError: regexp.MustCompile("Error creating Teams messaging policy"),
			},
		},
	})
}
