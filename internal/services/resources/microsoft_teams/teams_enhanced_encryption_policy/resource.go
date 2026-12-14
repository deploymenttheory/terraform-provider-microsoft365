package teamsAdminAPIMicrosoftTeamsTeamsEnhancedEncryptionPolicy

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

	teamsenhancedencryptionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_enhanced_encryption_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
)

const (
	ResourceName  = "microsoft365_teams_admin_api_microsoft_teams_teams_enhanced_encryption_policy"
	CreateTimeout = 180
	UpdateTimeout = 180
	ReadTimeout   = 180
	DeleteTimeout = 180
)

var (
	// Basic resource interface (CRUD operations)
	_ resource.Resource = &TeamsEnhancedEncryptionPolicyResource{}

	// Allows the resource to be configured with the provider client
	_ resource.ResourceWithConfigure = &TeamsEnhancedEncryptionPolicyResource{}

	// Enables import functionality
	_ resource.ResourceWithImportState = &TeamsEnhancedEncryptionPolicyResource{}

	// Enables resource-level plan modification
	_ resource.ResourceWithModifyPlan = &TeamsEnhancedEncryptionPolicyResource{}

	// Enables resource-level configuration validation
	_ resource.ResourceWithConfigValidators = &TeamsEnhancedEncryptionPolicyResource{}

	// Enables identity schema for list resource support
	_ resource.ResourceWithIdentity = &TeamsEnhancedEncryptionPolicyResource{}
)

// TeamsEnhancedEncryptionPolicyResource manages custom Teams enhanced encryption policy instances through the Teams Admin API.
type TeamsEnhancedEncryptionPolicyResource struct {
	client *teamsenhancedencryptionpolicy.Service
}

// NewTeamsEnhancedEncryptionPolicyResource returns the resource registered by the provider.
func NewTeamsEnhancedEncryptionPolicyResource() resource.Resource {
	return &TeamsEnhancedEncryptionPolicyResource{}
}

// Metadata sets the Terraform resource type name.
func (r *TeamsEnhancedEncryptionPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure selects the SDK service from the provider's Teams client.
func (r *TeamsEnhancedEncryptionPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsEnhancedEncryptionPolicies
	}
}

// ImportState adopts a custom policy using its full Teams identity.
func (r *TeamsEnhancedEncryptionPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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
		resp.Diagnostics.AddError("Invalid Teams enhanced encryption policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// IdentitySchema defines the identity used by list operations to identify Teams enhanced encryption policies.
func (r *TeamsEnhancedEncryptionPolicyResource) IdentitySchema(_ context.Context, _ resource.IdentitySchemaRequest, resp *resource.IdentitySchemaResponse) {
	resp.IdentitySchema = identityschema.Schema{
		Attributes: map[string]identityschema.Attribute{
			"id": identityschema.StringAttribute{
				RequiredForImport: true,
			},
		},
	}
}

// Schema defines the custom policy name, settings, and timeouts.
func (r *TeamsEnhancedEncryptionPolicyResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a custom Teams enhanced encryption policy through the Teams Admin API. Controls end-to-end encryption options for Teams calls and meetings. " +
			"Omitted settings retain the value supplied by Teams. Assignments are managed separately. " +
			"Requires the public cloud and client secret or certificate authentication. See [TeamsEnhancedEncryptionPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsenhancedencryptionpolicy).",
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
			"calling_end_to_end_encryption_enabled_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Controls end-to-end encryption for one-to-one calls. Valid values are `Disabled`, `DisabledUserOverride`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Disabled", "DisabledUserOverride"),
				},
			},
			"meeting_end_to_end_encryption": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Controls whether meeting organizers can enable end-to-end encryption. Valid values are `Disabled`, `DisabledUserOverride`.",
				Validators: []validator.String{
					stringvalidator.OneOf("Disabled", "DisabledUserOverride"),
				},
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
