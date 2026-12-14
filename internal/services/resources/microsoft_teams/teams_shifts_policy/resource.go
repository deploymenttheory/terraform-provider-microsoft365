package teamsAdminAPIMicrosoftTeamsTeamsShiftsPolicy

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	teamsshiftspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_shifts_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	ResourceName       = "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy"
	defaultTimeout     = 180 * time.Second
	customPolicyPrefix = "Tag:"
)

var (
	_ resource.Resource                = &TeamsShiftsPolicyResource{}
	_ resource.ResourceWithConfigure   = &TeamsShiftsPolicyResource{}
	_ resource.ResourceWithImportState = &TeamsShiftsPolicyResource{}

	policyName = regexp.MustCompile(`^[^[:space:]:/\\?#%[:cntrl:]](?:[^:/\\?#%[:cntrl:]]*[^[:space:]:/\\?#%[:cntrl:]])?$`)
)

// TeamsShiftsPolicyResource manages custom Teams Shifts policy instances through the Teams Admin API.
type TeamsShiftsPolicyResource struct {
	client *teamsshiftspolicy.Service
}

// NewTeamsShiftsPolicyResource returns the resource registered by the provider.
func NewTeamsShiftsPolicyResource() resource.Resource {
	return &TeamsShiftsPolicyResource{}
}

// Metadata sets the Terraform resource type name.
func (r *TeamsShiftsPolicyResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

// Configure selects the SDK service from the provider's Teams client.
func (r *TeamsShiftsPolicyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsShiftsPolicies
	}
}

// ImportState adopts a custom policy using its full Teams identity.
func (r *TeamsShiftsPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	name, tagged := strings.CutPrefix(req.ID, customPolicyPrefix)
	if !tagged || !policyName.MatchString(name) || strings.EqualFold(name, "Global") || name == "." || name == ".." {
		resp.Diagnostics.AddError("Invalid Teams Shifts policy identity", "Import a custom policy using its full Tag:<name> identity.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// Schema defines the custom policy name, settings, and timeouts.
func (r *TeamsShiftsPolicyResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a custom Teams Shifts policy through the Teams Admin API. Controls off-shift notices, access grace periods, and schedule-owner permissions. " +
			"Omitted settings retain the value supplied by Teams. Assignments are managed separately. " +
			"Requires the public cloud and client secret or certificate authentication. See [TeamsShiftsPolicy](https://learn.microsoft.com/en-us/powershell/module/microsoftteams/new-csteamsshiftspolicy).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The full Teams policy identity in the form `Tag:<name>`.",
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
			"shift_notice_frequency": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "How often Teams shows an off-shift access notice. Examples include `Always`, `ShowOnceOnChange`, and `Never`.",
			},
			"shift_notice_message_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The message template used for the off-shift notice.",
			},
			"shift_notice_message_custom": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The custom off-shift notice text when a custom message is selected.",
			},
			"access_type": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The type of Teams access granted while off shift. Microsoft documents `UnrestrictedAccess_TeamsApp`.",
			},
			"access_grace_period_minutes": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The grace period in minutes around shift start and end for off-shift access.",
			},
			"enable_schedule_owner_permissions": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether team members can manage a Shifts schedule with schedule-owner permissions.",
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
