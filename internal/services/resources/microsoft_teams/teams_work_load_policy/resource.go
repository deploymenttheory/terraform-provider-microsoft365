package teamsAdminAPIMicrosoftTeamsTeamsWorkLoadPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/identityschema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"

	teamsworkloadpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_load_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
)

const (
	ResourceName  = "microsoft365_teams_admin_api_microsoft_teams_teams_work_load_policy"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &TeamsWorkLoadPolicyResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &TeamsWorkLoadPolicyResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &TeamsWorkLoadPolicyResource{}

	// Enables resource-level plan modification
	_ resource.ResourceWithModifyPlan = &TeamsWorkLoadPolicyResource{}

	// Enables resource-level configuration validation
	_ resource.ResourceWithConfigValidators = &TeamsWorkLoadPolicyResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &TeamsWorkLoadPolicyResource{}
)

// TeamsWorkLoadPolicyResource manages custom Teams workload policy instances through the Teams Admin API.
type TeamsWorkLoadPolicyResource struct {
	client *teamsworkloadpolicy.Service
}

// NewTeamsWorkLoadPolicyResource returns the resource registered by the provider.
func NewTeamsWorkLoadPolicyResource() resource.Resource {
	return &TeamsWorkLoadPolicyResource{}
}

// Metadata sets the Terraform resource type name.
func (r *TeamsWorkLoadPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure selects the SDK service from the provider's Teams client.
func (r *TeamsWorkLoadPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsWorkLoadPolicies
	}
}

// ImportState adopts a custom policy using its full Teams identity.
func (r *TeamsWorkLoadPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
		resp.Diagnostics.AddError("Invalid Teams workload policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// IdentitySchema defines the identity used by list operations to identify Teams workload policies.
func (r *TeamsWorkLoadPolicyResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the custom policy name, settings, and timeouts.
func (r *TeamsWorkLoadPolicyResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a custom Teams workload policy through the Teams Admin API. Controls which calling, meeting, and messaging workloads are enabled or pinned in Teams. " +
			"Omitted settings retain the value supplied by Teams. Assignments are managed separately. " +
			"Requires the public cloud and client secret or certificate authentication. See [TeamsWorkLoadPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsworkloadpolicy).",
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
				MarkdownDescription: "The description of the policy.",
			},
			"allow_calling": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the calling workload is enabled.",
			},
			"allow_calling_pinned": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the calling workload is pinned.",
			},
			"allow_meeting": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the meeting workload is enabled.",
			},
			"allow_meeting_pinned": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the meeting workload is pinned.",
			},
			"allow_messaging": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the messaging workload is enabled.",
			},
			"allow_messaging_pinned": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether the messaging workload is pinned.",
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
