package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsmessagingpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsMessagingPolicyResourceModel) (teamsmessagingpolicy.Settings, []path.Path) {
	var settings teamsmessagingpolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	stringForWrite := func(configured, planned types.String) types.String {
		if configured.IsNull() {
			return types.StringNull()
		}
		return planned
	}
	boolForWrite := func(configured, planned types.Bool) types.Bool {
		if configured.IsNull() {
			return types.BoolNull()
		}
		return planned
	}

	convert.FrameworkToGraphString(stringForWrite(config.Description, plan.Description), func(value *string) {
		settings.Description = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("description"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowUrlPreviews, plan.AllowUrlPreviews), func(value *bool) {
		settings.AllowUrlPreviews = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_url_previews"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowOwnerDeleteMessage, plan.AllowOwnerDeleteMessage), func(value *bool) {
		settings.AllowOwnerDeleteMessage = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_owner_delete_message"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowUserEditMessage, plan.AllowUserEditMessage), func(value *bool) {
		settings.AllowUserEditMessage = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_user_edit_message"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowUserDeleteMessage, plan.AllowUserDeleteMessage), func(value *bool) {
		settings.AllowUserDeleteMessage = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_user_delete_message"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.UsersCanDeleteBotMessages, plan.UsersCanDeleteBotMessages), func(value *bool) {
		settings.UsersCanDeleteBotMessages = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("users_can_delete_bot_messages"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowUserDeleteChat, plan.AllowUserDeleteChat), func(value *bool) {
		settings.AllowUserDeleteChat = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_user_delete_chat"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowUserChat, plan.AllowUserChat), func(value *bool) {
		settings.AllowUserChat = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_user_chat"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowRemoveUser, plan.AllowRemoveUser), func(value *bool) {
		settings.AllowRemoveUser = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_remove_user"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowGiphy, plan.AllowGiphy), func(value *bool) {
		settings.AllowGiphy = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_giphy"))
	})
	convert.FrameworkToGraphString(stringForWrite(config.GiphyRatingType, plan.GiphyRatingType), func(value *string) {
		settings.GiphyRatingType = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("giphy_rating_type"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowGiphyDisplay, plan.AllowGiphyDisplay), func(value *bool) {
		settings.AllowGiphyDisplay = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_giphy_display"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowPasteInternetImage, plan.AllowPasteInternetImage), func(value *bool) {
		settings.AllowPasteInternetImage = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_paste_internet_image"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowMemes, plan.AllowMemes), func(value *bool) {
		settings.AllowMemes = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_memes"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowImmersiveReader, plan.AllowImmersiveReader), func(value *bool) {
		settings.AllowImmersiveReader = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_immersive_reader"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowStickers, plan.AllowStickers), func(value *bool) {
		settings.AllowStickers = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_stickers"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowUserTranslation, plan.AllowUserTranslation), func(value *bool) {
		settings.AllowUserTranslation = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_user_translation"))
	})
	convert.FrameworkToGraphString(stringForWrite(config.ReadReceiptsEnabledType, plan.ReadReceiptsEnabledType), func(value *string) {
		settings.ReadReceiptsEnabledType = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("read_receipts_enabled_type"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowPriorityMessages, plan.AllowPriorityMessages), func(value *bool) {
		settings.AllowPriorityMessages = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_priority_messages"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowSmartReply, plan.AllowSmartReply), func(value *bool) {
		settings.AllowSmartReply = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_smart_reply"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowSmartCompose, plan.AllowSmartCompose), func(value *bool) {
		settings.AllowSmartCompose = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_smart_compose"))
	})
	convert.FrameworkToGraphString(
		stringForWrite(config.ChannelsInChatListEnabledType, plan.ChannelsInChatListEnabledType),
		func(value *string) {
			settings.ChannelsInChatListEnabledType = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("channels_in_chat_list_enabled_type"))
		},
	)
	convert.FrameworkToGraphString(stringForWrite(config.AudioMessageEnabledType, plan.AudioMessageEnabledType), func(value *string) {
		settings.AudioMessageEnabledType = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("audio_message_enabled_type"))
	})
	convert.FrameworkToGraphString(stringForWrite(config.ChatPermissionRole, plan.ChatPermissionRole), func(value *string) {
		settings.ChatPermissionRole = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("chat_permission_role"))
	})
	convert.FrameworkToGraphBool(
		boolForWrite(config.AllowFullChatPermissionUserToDeleteAnyMessage, plan.AllowFullChatPermissionUserToDeleteAnyMessage),
		func(value *bool) {
			settings.AllowFullChatPermissionUserToDeleteAnyMessage = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("allow_full_chat_permission_user_to_delete_any_message"))
		},
	)
	convert.FrameworkToGraphBool(boolForWrite(config.AllowFluidCollaborate, plan.AllowFluidCollaborate), func(value *bool) {
		settings.AllowFluidCollaborate = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_fluid_collaborate"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowVideoMessages, plan.AllowVideoMessages), func(value *bool) {
		settings.AllowVideoMessages = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_video_messages"))
	})
	convert.FrameworkToGraphBool(
		boolForWrite(config.AllowCommunicationComplianceEndUserReporting, plan.AllowCommunicationComplianceEndUserReporting),
		func(value *bool) {
			settings.AllowCommunicationComplianceEndUserReporting = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("allow_communication_compliance_end_user_reporting"))
		},
	)
	convert.FrameworkToGraphBool(boolForWrite(config.AllowChatWithGroup, plan.AllowChatWithGroup), func(value *bool) {
		settings.AllowChatWithGroup = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_chat_with_group"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowSecurityEndUserReporting, plan.AllowSecurityEndUserReporting), func(value *bool) {
		settings.AllowSecurityEndUserReporting = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_security_end_user_reporting"))
	})
	convert.FrameworkToGraphString(stringForWrite(config.InOrganizationChatControl, plan.InOrganizationChatControl), func(value *string) {
		settings.InOrganizationChatControl = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("in_organization_chat_control"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.AllowGroupChatJoinLinks, plan.AllowGroupChatJoinLinks), func(value *bool) {
		settings.AllowGroupChatJoinLinks = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_group_chat_join_links"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.CreateCustomEmojis, plan.CreateCustomEmojis), func(value *bool) {
		settings.CreateCustomEmojis = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("create_custom_emojis"))
	})
	convert.FrameworkToGraphBool(
		boolForWrite(config.UseB2BInvitesToAddExternalUsers, plan.UseB2BInvitesToAddExternalUsers),
		func(value *bool) {
			settings.UseB2BInvitesToAddExternalUsers = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("use_b2b_invites_to_add_external_users"))
		},
	)
	convert.FrameworkToGraphBool(boolForWrite(config.AllowProactiveSummaries, plan.AllowProactiveSummaries), func(value *bool) {
		settings.AllowProactiveSummaries = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_proactive_summaries"))
	})
	convert.FrameworkToGraphBool(boolForWrite(config.DeleteCustomEmojis, plan.DeleteCustomEmojis), func(value *bool) {
		settings.DeleteCustomEmojis = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("delete_custom_emojis"))
	})
	convert.FrameworkToGraphString(
		stringForWrite(config.AutoShareFilesInExternalChats, plan.AutoShareFilesInExternalChats),
		func(value *string) {
			settings.AutoShareFilesInExternalChats = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("auto_share_files_in_external_chats"))
		},
	)
	convert.FrameworkToGraphString(
		stringForWrite(config.DesignerForBackgroundsAndImages, plan.DesignerForBackgroundsAndImages),
		func(value *string) {
			settings.DesignerForBackgroundsAndImages = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("designer_for_backgrounds_and_images"))
		},
	)
	convert.FrameworkToGraphBool(boolForWrite(config.AllowCustomGroupChatAvatars, plan.AllowCustomGroupChatAvatars), func(value *bool) {
		settings.AllowCustomGroupChatAvatars = policy.Set(*value)
		writtenPaths = append(writtenPaths, path.Root("allow_custom_group_chat_avatars"))
	})
	return settings, writtenPaths
}
