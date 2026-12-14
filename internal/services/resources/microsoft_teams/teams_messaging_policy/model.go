package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsMessagingPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsMessagingPolicyResourceModel struct {
	ID                                            types.String   `tfsdk:"id"`
	Name                                          types.String   `tfsdk:"name"`
	Description                                   types.String   `tfsdk:"description"`
	AllowUrlPreviews                              types.Bool     `tfsdk:"allow_url_previews"`
	AllowOwnerDeleteMessage                       types.Bool     `tfsdk:"allow_owner_delete_message"`
	AllowUserEditMessage                          types.Bool     `tfsdk:"allow_user_edit_message"`
	AllowUserDeleteMessage                        types.Bool     `tfsdk:"allow_user_delete_message"`
	UsersCanDeleteBotMessages                     types.Bool     `tfsdk:"users_can_delete_bot_messages"`
	AllowUserDeleteChat                           types.Bool     `tfsdk:"allow_user_delete_chat"`
	AllowUserChat                                 types.Bool     `tfsdk:"allow_user_chat"`
	AllowRemoveUser                               types.Bool     `tfsdk:"allow_remove_user"`
	AllowGiphy                                    types.Bool     `tfsdk:"allow_giphy"`
	GiphyRatingType                               types.String   `tfsdk:"giphy_rating_type"`
	AllowGiphyDisplay                             types.Bool     `tfsdk:"allow_giphy_display"`
	AllowPasteInternetImage                       types.Bool     `tfsdk:"allow_paste_internet_image"`
	AllowMemes                                    types.Bool     `tfsdk:"allow_memes"`
	AllowImmersiveReader                          types.Bool     `tfsdk:"allow_immersive_reader"`
	AllowStickers                                 types.Bool     `tfsdk:"allow_stickers"`
	AllowUserTranslation                          types.Bool     `tfsdk:"allow_user_translation"`
	ReadReceiptsEnabledType                       types.String   `tfsdk:"read_receipts_enabled_type"`
	AllowPriorityMessages                         types.Bool     `tfsdk:"allow_priority_messages"`
	AllowSmartReply                               types.Bool     `tfsdk:"allow_smart_reply"`
	AllowSmartCompose                             types.Bool     `tfsdk:"allow_smart_compose"`
	ChannelsInChatListEnabledType                 types.String   `tfsdk:"channels_in_chat_list_enabled_type"`
	AudioMessageEnabledType                       types.String   `tfsdk:"audio_message_enabled_type"`
	ChatPermissionRole                            types.String   `tfsdk:"chat_permission_role"`
	AllowFullChatPermissionUserToDeleteAnyMessage types.Bool     `tfsdk:"allow_full_chat_permission_user_to_delete_any_message"`
	AllowFluidCollaborate                         types.Bool     `tfsdk:"allow_fluid_collaborate"`
	AllowVideoMessages                            types.Bool     `tfsdk:"allow_video_messages"`
	AllowCommunicationComplianceEndUserReporting  types.Bool     `tfsdk:"allow_communication_compliance_end_user_reporting"`
	AllowChatWithGroup                            types.Bool     `tfsdk:"allow_chat_with_group"`
	AllowSecurityEndUserReporting                 types.Bool     `tfsdk:"allow_security_end_user_reporting"`
	InOrganizationChatControl                     types.String   `tfsdk:"in_organization_chat_control"`
	AllowGroupChatJoinLinks                       types.Bool     `tfsdk:"allow_group_chat_join_links"`
	CreateCustomEmojis                            types.Bool     `tfsdk:"create_custom_emojis"`
	UseB2BInvitesToAddExternalUsers               types.Bool     `tfsdk:"use_b2b_invites_to_add_external_users"`
	AllowProactiveSummaries                       types.Bool     `tfsdk:"allow_proactive_summaries"`
	DeleteCustomEmojis                            types.Bool     `tfsdk:"delete_custom_emojis"`
	AutoShareFilesInExternalChats                 types.String   `tfsdk:"auto_share_files_in_external_chats"`
	DesignerForBackgroundsAndImages               types.String   `tfsdk:"designer_for_backgrounds_and_images"`
	AllowCustomGroupChatAvatars                   types.Bool     `tfsdk:"allow_custom_group_chat_avatars"`
	Timeouts                                      timeouts.Value `tfsdk:"timeouts"`
}
