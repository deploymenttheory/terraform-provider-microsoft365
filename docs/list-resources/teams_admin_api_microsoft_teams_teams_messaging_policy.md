---
page_title: "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy List Resource - terraform-provider-microsoft365"
subcategory: "Microsoft Teams"

description: |-
  Lists custom Teams messaging policies through the Teams Admin API. Use terraform query to discover the full Tag:<name> identities for import.
---

# microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy (List Resource)

Lists custom Teams messaging policies through the Teams Admin API. Use `terraform query` to discover the full `Tag:<name>` identities for import.

Use the list resource to discover existing Teams messaging policies and obtain their identities for Terraform import.

## Microsoft Documentation

- [Teams messaging policy documentation](https://learn.microsoft.com/en-us/microsoftteams/messaging-policies-in-teams)
- [Application-based authentication in Teams](https://learn.microsoft.com/en-us/microsoftteams/teams-powershell-application-authentication)

## Teams Admin API Permissions

**Required:**

- An application identity authorized to read Teams messaging policies in the target tenant.
- Provider configuration with `cloud = "public"` and either `auth_method = "client_secret"` or `auth_method = "client_certificate"`.

## Version History

| Version | Status | Notes |
|---------|--------|-------|
| v1.9.0 | Experimental | Initial release |

## Example Usage

### Maximal managed-resource example

```terraform
resource "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy" "example" {
  name                                                  = "terraform-teams-messaging-policy"
  description                                           = "Controls chat content for managed users"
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
```

## Important Notes

### Policy discovery

- List results include named policies with a `Tag:<name>` identity that Terraform can import.
- Set `include_resource = true` to return the settings alongside the policy identity.
