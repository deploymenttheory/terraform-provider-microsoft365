resource "random_string" "suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy" "test" {
  name                                                  = "acc-test-teams-messaging-policy-${random_string.suffix.result}"
  description                                           = "Terraform maximal messaging policy"
  allow_url_previews                                    = true
  allow_owner_delete_message                            = false
  allow_user_edit_message                               = false
  allow_user_delete_message                             = true
  users_can_delete_bot_messages                         = false
  allow_user_delete_chat                                = true
  allow_user_chat                                       = true
  allow_remove_user                                     = true
  allow_giphy                                           = false
  giphy_rating_type                                     = "Moderate"
  allow_giphy_display                                   = true
  allow_paste_internet_image                            = true
  allow_memes                                           = true
  allow_immersive_reader                                = true
  allow_stickers                                        = true
  allow_user_translation                                = true
  read_receipts_enabled_type                            = "UserPreference"
  allow_priority_messages                               = true
  allow_smart_reply                                     = true
  allow_smart_compose                                   = true
  channels_in_chat_list_enabled_type                    = "DisabledUserOverride"
  audio_message_enabled_type                            = "ChatsAndChannels"
  chat_permission_role                                  = "Restricted"
  allow_full_chat_permission_user_to_delete_any_message = false
  allow_fluid_collaborate                               = false
  allow_video_messages                                  = true
  allow_communication_compliance_end_user_reporting     = true
  allow_chat_with_group                                 = true
  allow_security_end_user_reporting                     = true
  in_organization_chat_control                          = "BlockingDisallowed"
  allow_group_chat_join_links                           = true
  create_custom_emojis                                  = true
  use_b2b_invites_to_add_external_users                 = true
  allow_proactive_summaries                             = true
  delete_custom_emojis                                  = false
  auto_share_files_in_external_chats                    = "Enabled"
  designer_for_backgrounds_and_images                   = "Enabled"
  allow_custom_group_chat_avatars                       = true

  timeouts = {
    create = "120s"
    read   = "45s"
    update = "120s"
    delete = "120s"
  }
}
