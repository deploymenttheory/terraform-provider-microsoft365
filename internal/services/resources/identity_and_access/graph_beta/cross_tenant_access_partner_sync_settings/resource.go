package graphBetaCrossTenantAccessPartnerSyncSettings

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	ResourceName  = "microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_sync_settings"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &CrossTenantAccessPartnerSyncSettingsResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &CrossTenantAccessPartnerSyncSettingsResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &CrossTenantAccessPartnerSyncSettingsResource{}

	// Enables config-level validation
	_ resource.ResourceWithValidateConfig = &CrossTenantAccessPartnerSyncSettingsResource{}
)

func NewCrossTenantAccessPartnerSyncSettingsResource() resource.Resource {
	return &CrossTenantAccessPartnerSyncSettingsResource{
		ReadPermissions: []string{
			"Policy.Read.All",
		},
		WritePermissions: []string{
			"Policy.ReadWrite.CrossTenantAccess",
		},
	}
}

type CrossTenantAccessPartnerSyncSettingsResource struct {
	client           *msgraphbetasdk.GraphServiceClient
	ReadPermissions  []string
	WritePermissions []string
}

// Metadata returns the resource type name.
func (r *CrossTenantAccessPartnerSyncSettingsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure sets the client for the resource.
func (r *CrossTenantAccessPartnerSyncSettingsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = client.SetGraphBetaClientForResource(ctx, req, resp, ResourceName)
}

// ImportState imports the resource state. The import ID is the partner tenant ID.
func (r *CrossTenantAccessPartnerSyncSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("tenant_id"), req, resp)
}

// Schema defines the resource schema.
func (r *CrossTenantAccessPartnerSyncSettingsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the cross-tenant identity synchronization policy for a partner tenant in Microsoft Entra ID using the `/policies/crossTenantAccessPolicy/partners/{id}/identitySynchronization` endpoint. " +
			"One resource manages inbound user and group synchronization together, because Graph stores both in a single policy object. " +
			"This is the configuration Microsoft Entra multitenant organization (MTO) and cross-tenant synchronization use to allow a partner tenant to sync users and groups into your tenant.\n\n" +
			"The partner configuration (`microsoft365_graph_beta_identity_and_access_cross_tenant_access_partner_settings`) must exist first.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier for the identity synchronization policy. This is the same as the `tenant_id`.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"tenant_id": schema.StringAttribute{
				MarkdownDescription: "The tenant ID of the partner Microsoft Entra organization. A partner configuration for this tenant must already exist. Changing this forces a new resource.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.RegexMatches(regexp.MustCompile(constants.GuidRegex), "must be a valid GUID in the format 00000000-0000-0000-0000-000000000000"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "Display name for the cross-tenant identity synchronization policy. Use the name of the partner Microsoft Entra tenant to easily identify the policy.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"user_sync_inbound": schema.SingleNestedAttribute{
				MarkdownDescription: "Determines whether users are synchronized from the partner tenant to your tenant.",
				Required:            true,
				Attributes: map[string]schema.Attribute{
					"is_sync_allowed": schema.BoolAttribute{
						MarkdownDescription: "Specifies whether users can be synchronized from the partner tenant. " +
							"When set to `false`, any current user synchronization from the partner tenant to your tenant stops. This has no impact on existing users who have already been synchronized. " +
							"When omitted, the setting is not managed: the existing value is kept and read into state, and no `userSyncInbound` object is sent.",
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Bool{
							boolplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
			"group_sync_inbound": schema.SingleNestedAttribute{
				MarkdownDescription: "Determines whether groups are synchronized from the partner tenant to your tenant. " +
					"Group synchronization requires user synchronization: `is_sync_allowed = true` is only valid when `user_sync_inbound.is_sync_allowed` is also `true`. " +
					"Omit the block to leave group synchronization unset; removing it from an existing configuration clears the setting. " +
					"An empty block (`group_sync_inbound = {}`) leaves the existing setting unmanaged instead.",
				Optional: true,
				Attributes: map[string]schema.Attribute{
					"is_sync_allowed": schema.BoolAttribute{
						MarkdownDescription: "Specifies whether groups can be synchronized from the partner tenant. " +
							"When set to `false`, any current group synchronization from the partner tenant to your tenant stops. This has no impact on existing groups that have already been synchronized. " +
							"When omitted, the setting is not managed: the existing value is kept and read into state, and no `groupSyncInbound` object is sent.",
						Optional: true,
						Computed: true,
						PlanModifiers: []planmodifier.Bool{
							boolplanmodifier.UseStateForUnknown(),
						},
					},
				},
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
