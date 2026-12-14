package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teamsapppermissionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
)

const (
	ResourceName  = "microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &TeamsAppPermissionPolicyResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &TeamsAppPermissionPolicyResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &TeamsAppPermissionPolicyResource{}

	// Enables resource-level plan modification
	_ resource.ResourceWithModifyPlan = &TeamsAppPermissionPolicyResource{}

	// Enables resource-level configuration validation
	_ resource.ResourceWithConfigValidators = &TeamsAppPermissionPolicyResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &TeamsAppPermissionPolicyResource{}
)

// TeamsAppPermissionPolicyResource manages named Teams app permission policies through the Teams Admin API.
type TeamsAppPermissionPolicyResource struct {
	client *teamsapppermissionpolicy.Service
}

// NewTeamsAppPermissionPolicyResource returns the resource registered by the provider.
func NewTeamsAppPermissionPolicyResource() resource.Resource {
	return &TeamsAppPermissionPolicyResource{}
}

// Metadata returns the Terraform resource type name.
func (r *TeamsAppPermissionPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure sets the client for the resource.
func (r *TeamsAppPermissionPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsAppPermissionPolicies
	}
}

// ImportState imports the resource by its full Teams identity.
func (r *TeamsAppPermissionPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
		resp.Diagnostics.AddError("Invalid Teams app permission policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// IdentitySchema defines the identity used by list operations to identify Teams app permission policies.
func (r *TeamsAppPermissionPolicyResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the resource configuration and state.
func (r *TeamsAppPermissionPolicyResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a custom Microsoft Teams app permission policy through the Teams Admin API. " +
			"The policy defines app access rules for three catalogs. User and group assignments are managed separately. " +
			"Requires the public cloud, client secret or certificate authentication, and a tenant where legacy app permission policies still apply. " +
			"See [Microsoft Teams app permission policies](https://learn.microsoft.com/en-us/microsoftteams/teams-app-permission-policies).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The full Teams configuration identity, in the form `Tag:<name>`.",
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
				MarkdownDescription: "The description displayed for this policy. An empty string clears the description. When omitted, Teams supplies the value.",
			},
			"default_catalog_apps_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The permission mode for Microsoft apps. Use `default_catalog_apps` to specify the app IDs for this catalog. When omitted, Teams supplies the value. Valid values are `AllowedAppList`, `BlockedAppList`.",
				Validators: []validator.String{
					stringvalidator.OneOf("AllowedAppList", "BlockedAppList"),
				},
			},
			"global_catalog_apps_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The permission mode for third-party apps. Use `global_catalog_apps` to specify the app IDs for this catalog. When omitted, Teams supplies the value. Valid values are `AllowedAppList`, `BlockedAppList`.",
				Validators: []validator.String{
					stringvalidator.OneOf("AllowedAppList", "BlockedAppList"),
				},
			},
			"private_catalog_apps_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The permission mode for custom apps published to the organization catalog. Use `private_catalog_apps` to specify the app IDs for this catalog. When omitted, Teams supplies the value. Valid values are `AllowedAppList`, `BlockedAppList`.",
				Validators: []validator.String{
					stringvalidator.OneOf("AllowedAppList", "BlockedAppList"),
				},
			},
			"default_catalog_apps": schema.SetAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "The set of Microsoft app IDs used by `default_catalog_apps_type`. A configured value replaces the entire catalog selection. Set `[]` to clear it, or omit the attribute to retain the Teams value.",
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"global_catalog_apps": schema.SetAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "The set of third-party app IDs used by `global_catalog_apps_type`. A configured value replaces the entire catalog selection. Set `[]` to clear it, or omit the attribute to retain the Teams value.",
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"private_catalog_apps": schema.SetAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "The set of organization app IDs used by `private_catalog_apps_type`. A configured value replaces the entire catalog selection. Set `[]` to clear it, or omit the attribute to retain the Teams value.",
				Validators: []validator.Set{
					setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1)),
				},
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
