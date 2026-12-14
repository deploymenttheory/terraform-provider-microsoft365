package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teamsapppermissionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	ResourceName       = "microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy"
	defaultTimeout     = 180 * time.Second
	customPolicyPrefix = "Tag:"
)

var (
	_ resource.Resource                = &TeamsAppPermissionPolicyResource{}
	_ resource.ResourceWithConfigure   = &TeamsAppPermissionPolicyResource{}
	_ resource.ResourceWithImportState = &TeamsAppPermissionPolicyResource{}

	policyName = regexp.MustCompile(`^[^[:space:]:/\\?#%[:cntrl:]](?:[^:/\\?#%[:cntrl:]]*[^[:space:]:/\\?#%[:cntrl:]])?$`)
)

type TeamsAppPermissionPolicyResource struct {
	client *teamsapppermissionpolicy.Service
}

func NewTeamsAppPermissionPolicyResource() resource.Resource {
	return &TeamsAppPermissionPolicyResource{}
}

func (r *TeamsAppPermissionPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

func (r *TeamsAppPermissionPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsAppPermissionPolicies
	}
}

func (r *TeamsAppPermissionPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	name, custom := strings.CutPrefix(req.ID, customPolicyPrefix)
	if !custom || !policyName.MatchString(name) || strings.EqualFold(name, "Global") || name == "." || name == ".." {
		resp.Diagnostics.AddError("Invalid Teams app permission policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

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
				Validators: []validator.String{
					stringvalidator.RegexMatches(policyName, "must be an unscoped policy name without surrounding whitespace or URL delimiters"),
					stringvalidator.NoneOfCaseInsensitive("Global", ".", ".."),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The description displayed for this policy. An empty string clears the description. When omitted, Teams supplies the value.",
			},
			"default_catalog_apps_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The permission mode for Microsoft apps, such as `AllowedAppList` or `BlockedAppList`. Use `default_catalog_apps` to specify the app IDs for this catalog. When omitted, Teams supplies the value.",
			},
			"global_catalog_apps_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The permission mode for third-party apps, such as `AllowedAppList` or `BlockedAppList`. Use `global_catalog_apps` to specify the app IDs for this catalog. When omitted, Teams supplies the value.",
			},
			"private_catalog_apps_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The permission mode for custom apps published to the organization catalog, such as `AllowedAppList` or `BlockedAppList`. Use `private_catalog_apps` to specify the app IDs for this catalog. When omitted, Teams supplies the value.",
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
