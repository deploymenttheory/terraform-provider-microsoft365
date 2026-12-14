package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy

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

	teamsnotificationandfeedspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_notification_and_feeds_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
)

const (
	ResourceName  = "microsoft365_teams_admin_api_microsoft_teams_teams_notification_and_feeds_policy"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &TeamsNotificationAndFeedsPolicyResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &TeamsNotificationAndFeedsPolicyResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &TeamsNotificationAndFeedsPolicyResource{}

	// Enables resource-level plan modification
	_ resource.ResourceWithModifyPlan = &TeamsNotificationAndFeedsPolicyResource{}

	// Enables resource-level configuration validation
	_ resource.ResourceWithConfigValidators = &TeamsNotificationAndFeedsPolicyResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &TeamsNotificationAndFeedsPolicyResource{}
)

// TeamsNotificationAndFeedsPolicyResource manages custom Teams notification and feeds policy instances through the Teams Admin API.
type TeamsNotificationAndFeedsPolicyResource struct {
	client *teamsnotificationandfeedspolicy.Service
}

// NewTeamsNotificationAndFeedsPolicyResource returns the resource registered by the provider.
func NewTeamsNotificationAndFeedsPolicyResource() resource.Resource {
	return &TeamsNotificationAndFeedsPolicyResource{}
}

// Metadata sets the Terraform resource type name.
func (r *TeamsNotificationAndFeedsPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure selects the SDK service from the provider's Teams client.
func (r *TeamsNotificationAndFeedsPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsNotificationAndFeedsPolicies
	}
}

// ImportState adopts a custom policy using its full Teams identity.
func (r *TeamsNotificationAndFeedsPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
		resp.Diagnostics.AddError("Invalid Teams notification and feeds policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// IdentitySchema defines the identity used by list operations to identify Teams notification and feeds policies.
func (r *TeamsNotificationAndFeedsPolicyResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the custom policy name, settings, and timeouts.
func (r *TeamsNotificationAndFeedsPolicyResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a custom Teams notification and feeds policy through the Teams Admin API. Controls the suggested and trending feeds in Teams. " +
			"Omitted settings retain the value supplied by Teams. Assignments are managed separately. " +
			"Requires the public cloud and client secret or certificate authentication. See [TeamsNotificationAndFeedsPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsnotificationandfeedspolicy).",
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
			"suggested_feeds_enabled_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Controls availability of the suggested feed and whether users can override the setting. Valid values are `Disabled`, `EnabledUserOverride`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Disabled", "EnabledUserOverride"),
				},
			},
			"trending_feeds_enabled_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Controls availability of the trending feed and whether users can override the setting. Valid values are `Disabled`, `EnabledUserOverride`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Disabled", "EnabledUserOverride"),
				},
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
