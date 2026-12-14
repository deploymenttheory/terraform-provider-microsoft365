package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy

import (
	teamsmessagingpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsMessagingPolicyResourceModel, remote *teamsmessagingpolicy.Policy) {
	state.Description = convert.GraphToFrameworkString(remote.Description)
	state.AllowUrlPreviews = convert.GraphToFrameworkBool(remote.AllowUrlPreviews)
	state.AllowOwnerDeleteMessage = convert.GraphToFrameworkBool(remote.AllowOwnerDeleteMessage)
	state.AllowUserEditMessage = convert.GraphToFrameworkBool(remote.AllowUserEditMessage)
	state.AllowUserDeleteMessage = convert.GraphToFrameworkBool(remote.AllowUserDeleteMessage)
	state.UsersCanDeleteBotMessages = convert.GraphToFrameworkBool(remote.UsersCanDeleteBotMessages)
	state.AllowUserDeleteChat = convert.GraphToFrameworkBool(remote.AllowUserDeleteChat)
	state.AllowUserChat = convert.GraphToFrameworkBool(remote.AllowUserChat)
	state.AllowRemoveUser = convert.GraphToFrameworkBool(remote.AllowRemoveUser)
	state.AllowGiphy = convert.GraphToFrameworkBool(remote.AllowGiphy)
	state.GiphyRatingType = convert.GraphToFrameworkString(remote.GiphyRatingType)
	state.AllowGiphyDisplay = convert.GraphToFrameworkBool(remote.AllowGiphyDisplay)
	state.AllowPasteInternetImage = convert.GraphToFrameworkBool(remote.AllowPasteInternetImage)
	state.AllowMemes = convert.GraphToFrameworkBool(remote.AllowMemes)
	state.AllowImmersiveReader = convert.GraphToFrameworkBool(remote.AllowImmersiveReader)
	state.AllowStickers = convert.GraphToFrameworkBool(remote.AllowStickers)
	state.AllowUserTranslation = convert.GraphToFrameworkBool(remote.AllowUserTranslation)
	state.ReadReceiptsEnabledType = convert.GraphToFrameworkString(remote.ReadReceiptsEnabledType)
	state.AllowPriorityMessages = convert.GraphToFrameworkBool(remote.AllowPriorityMessages)
	state.AllowSmartReply = convert.GraphToFrameworkBool(remote.AllowSmartReply)
	state.AllowSmartCompose = convert.GraphToFrameworkBool(remote.AllowSmartCompose)
	state.ChannelsInChatListEnabledType = convert.GraphToFrameworkString(remote.ChannelsInChatListEnabledType)
	state.AudioMessageEnabledType = convert.GraphToFrameworkString(remote.AudioMessageEnabledType)
	state.ChatPermissionRole = convert.GraphToFrameworkString(remote.ChatPermissionRole)
	state.AllowFullChatPermissionUserToDeleteAnyMessage = convert.GraphToFrameworkBool(remote.AllowFullChatPermissionUserToDeleteAnyMessage)
	state.AllowFluidCollaborate = convert.GraphToFrameworkBool(remote.AllowFluidCollaborate)
	state.AllowVideoMessages = convert.GraphToFrameworkBool(remote.AllowVideoMessages)
	state.AllowCommunicationComplianceEndUserReporting = convert.GraphToFrameworkBool(remote.AllowCommunicationComplianceEndUserReporting)
	state.AllowChatWithGroup = convert.GraphToFrameworkBool(remote.AllowChatWithGroup)
	state.AllowSecurityEndUserReporting = convert.GraphToFrameworkBool(remote.AllowSecurityEndUserReporting)
	state.InOrganizationChatControl = convert.GraphToFrameworkString(remote.InOrganizationChatControl)
	state.AllowGroupChatJoinLinks = convert.GraphToFrameworkBool(remote.AllowGroupChatJoinLinks)
	state.CreateCustomEmojis = convert.GraphToFrameworkBool(remote.CreateCustomEmojis)
	state.UseB2BInvitesToAddExternalUsers = convert.GraphToFrameworkBool(remote.UseB2BInvitesToAddExternalUsers)
	state.AllowProactiveSummaries = convert.GraphToFrameworkBool(remote.AllowProactiveSummaries)
	state.DeleteCustomEmojis = convert.GraphToFrameworkBool(remote.DeleteCustomEmojis)
	state.AutoShareFilesInExternalChats = convert.GraphToFrameworkString(remote.AutoShareFilesInExternalChats)
	state.DesignerForBackgroundsAndImages = convert.GraphToFrameworkString(remote.DesignerForBackgroundsAndImages)
	state.AllowCustomGroupChatAvatars = convert.GraphToFrameworkBool(remote.AllowCustomGroupChatAvatars)
}
