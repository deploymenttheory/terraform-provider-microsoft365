package teamsAdminAPIMicrosoftTeamsTeamsMessagingPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	teamsmessagingpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_messaging_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
)

const (
	ResourceName  = "microsoft365_teams_admin_api_microsoft_teams_teams_messaging_policy"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &TeamsMessagingPolicyResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &TeamsMessagingPolicyResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &TeamsMessagingPolicyResource{}

	// Enables resource-level plan modification
	_ resource.ResourceWithModifyPlan = &TeamsMessagingPolicyResource{}

	// Enables resource-level configuration validation
	_ resource.ResourceWithConfigValidators = &TeamsMessagingPolicyResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &TeamsMessagingPolicyResource{}
)

// TeamsMessagingPolicyResource manages custom Teams messaging policy instances through the Teams Admin API.
type TeamsMessagingPolicyResource struct {
	client *teamsmessagingpolicy.Service
}

// NewTeamsMessagingPolicyResource returns the resource registered by the provider.
func NewTeamsMessagingPolicyResource() resource.Resource {
	return &TeamsMessagingPolicyResource{}
}

// Metadata sets the Terraform resource type name.
func (r *TeamsMessagingPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure selects the SDK service from the provider's Teams client.
func (r *TeamsMessagingPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsMessagingPolicies
	}
}

// ImportState adopts a custom policy using its full Teams identity.
func (r *TeamsMessagingPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// Accept the identity returned by terraform query and the ID used by terraform import.
	if req.ID == "" && req.Identity != nil {
		var identity sharedmodels.ResourceIdentity
		resp.Diagnostics.Append(req.Identity.Get(ctx, &identity)...)
		if resp.Diagnostics.HasError() {
			return
		}
		req.ID = identity.ID
	}

	if _, ok := attribute.TeamsAdminApiPolicyNameFromIdentity(req.ID); !ok {
		resp.Diagnostics.AddError("Invalid Teams messaging policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// IdentitySchema defines the identity used by list operations to identify Teams messaging policies.
func (r *TeamsMessagingPolicyResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the custom policy name, settings, and timeouts.
func (r *TeamsMessagingPolicyResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a custom Teams messaging policy through the Teams Admin API. Controls chat and messaging features such as editing, deletion, reactions and rich content. " +
			"Omitted settings retain the value supplied by Teams. Assignments are managed separately. " +
			"Requires the public cloud and client secret or certificate authentication. See [TeamsMessagingPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsmessagingpolicy).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The full Teams policy identity in the form `Tag:<name>`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "The custom policy name without the `Tag:` prefix. Changing the name replaces the policy.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The description displayed for the messaging policy. An empty string clears it.",
			},
			"allow_url_previews": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether Teams shows previews for URLs in messages.",
			},
			"allow_owner_delete_message": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether team owners can delete messages in their channels.",
			},
			"allow_user_edit_message": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can edit their own messages.",
			},
			"allow_user_delete_message": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can delete their own messages.",
			},
			"users_can_delete_bot_messages": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can delete messages sent by bots.",
			},
			"allow_user_delete_chat": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can delete chats from their chat list.",
			},
			"allow_user_chat": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can participate in private Teams chats.",
			},
			"allow_remove_user": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can remove other participants from group chats.",
			},
			"allow_giphy": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can send Giphy images in conversations.",
			},
			"giphy_rating_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The Giphy content rating applied when Giphy is enabled. Valid values are `Strict`, `Moderate`, `NoRestriction`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Strict", "Moderate", "NoRestriction"),
				},
			},
			"allow_giphy_display": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether Teams displays Giphy images in conversations.",
			},
			"allow_paste_internet_image": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can paste images from the internet into conversations.",
			},
			"allow_memes": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can send memes in conversations.",
			},
			"allow_immersive_reader": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can open messages in Immersive Reader.",
			},
			"allow_stickers": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can send stickers in conversations.",
			},
			"allow_user_translation": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can translate messages in Teams.",
			},
			"read_receipts_enabled_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The read-receipt mode for Teams chats. Valid values are `UserPreference`, `Everyone`, `None`.",
				Validators: []validator.String{
					stringvalidator.OneOf("UserPreference", "Everyone", "None"),
				},
			},
			"allow_priority_messages": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can send priority notifications with messages.",
			},
			"allow_smart_reply": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether Teams offers suggested replies in chat.",
			},
			"allow_smart_compose": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether Teams offers writing suggestions while users compose messages.",
			},
			"channels_in_chat_list_enabled_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The mode that controls how Teams shows channels in the chat list. Valid values are `DisabledUserOverride`, `EnabledUserOverride`.",
				Validators: []validator.String{
					stringvalidator.OneOf("DisabledUserOverride", "EnabledUserOverride"),
				},
			},
			"audio_message_enabled_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The mode for sending audio messages in Teams chats. Valid values are `ChatsAndChannels`, `ChatsOnly`, `Disabled`.",
				Validators: []validator.String{
					stringvalidator.OneOf("ChatsAndChannels", "ChatsOnly", "Disabled"),
				},
			},
			"chat_permission_role": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The user's role for supervised chat. Valid values are `Full`, `Limited`, `Restricted`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Full", "Limited", "Restricted"),
				},
			},
			"allow_full_chat_permission_user_to_delete_any_message": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether a user with full chat permissions can delete another user's messages in supervised chat.",
			},
			"allow_fluid_collaborate": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can collaborate in Loop components in Teams.",
			},
			"allow_video_messages": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can send video messages in Teams chats.",
			},
			"allow_communication_compliance_end_user_reporting": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can report messages for communication compliance review.",
			},
			"allow_chat_with_group": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can start chats using groups.",
			},
			"allow_security_end_user_reporting": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can report messages for security review.",
			},
			"in_organization_chat_control": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The access mode for chats with users in the organization. Valid values are `BlockingAllowed`, `BlockingDisallowed`.",
				Validators: []validator.String{
					stringvalidator.OneOf("BlockingAllowed", "BlockingDisallowed"),
				},
			},
			"allow_group_chat_join_links": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can create join links for group chats.",
			},
			"create_custom_emojis": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can create custom emoji.",
			},
			"use_b2b_invites_to_add_external_users": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether adding external users to chats can use Microsoft Entra B2B invitations.",
			},
			"allow_proactive_summaries": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether Teams can offer proactive summaries in conversations.",
			},
			"delete_custom_emojis": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can delete custom emoji.",
			},
			"auto_share_files_in_external_chats": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The mode for automatically sharing files in chats with external users. Valid values are `Enabled`, `Disabled`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Enabled", "Disabled"),
				},
			},
			"designer_for_backgrounds_and_images": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The setting for using Microsoft Designer for Teams backgrounds and images. Valid values are `Enabled`, `Disabled`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Enabled", "Disabled"),
				},
			},
			"allow_custom_group_chat_avatars": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether users can set custom avatars for group chats.",
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
