package graphBetaApplicationsOnPremisesDefaultConnectorGroup

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	ResourceName  = "microsoft365_graph_beta_applications_on_premises_default_connector_group"
	CreateTimeout = 180
	ReadTimeout   = 180
	UpdateTimeout = 180
	DeleteTimeout = 180
)

var (
	_ resource.Resource                = &OnPremisesDefaultConnectorGroupResource{}
	_ resource.ResourceWithConfigure   = &OnPremisesDefaultConnectorGroupResource{}
	_ resource.ResourceWithImportState = &OnPremisesDefaultConnectorGroupResource{}
)

// OnPremisesDefaultConnectorGroupResource manages the system-managed tenant default connector group.
type OnPremisesDefaultConnectorGroupResource struct {
	client           *msgraphbetasdk.GraphServiceClient
	ReadPermissions  []string
	WritePermissions []string
	ResourcePath     string
}

func NewOnPremisesDefaultConnectorGroupResource() resource.Resource {
	return &OnPremisesDefaultConnectorGroupResource{
		ReadPermissions:  []string{"Directory.Read.All"},
		WritePermissions: []string{"Directory.ReadWrite.All"},
		ResourcePath:     "/onPremisesPublishingProfiles/applicationProxy/connectorGroups",
	}
}

func (r *OnPremisesDefaultConnectorGroupResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

func (r *OnPremisesDefaultConnectorGroupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = client.SetGraphBetaClientForResource(ctx, req, resp, ResourceName)
}

// ImportState accepts the default connector group ID. Graph returns 404 for uppercase IDs, so it is lowercased.
func (r *OnPremisesDefaultConnectorGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id := strings.ToLower(strings.TrimSpace(req.ID))
	if _, err := uuid.Parse(id); err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Use the default connector group ID (GUID).")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func (r *OnPremisesDefaultConnectorGroupResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the Microsoft Entra Application Proxy tenant default connector group using the Microsoft Graph beta `/onPremisesPublishingProfiles/applicationProxy/connectorGroups` endpoint. " +
			"Create adopts the existing default connector group instead of creating one, and destroy only removes it from Terraform state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The ID of the default connector group. It differs per tenant.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name of the default connector group. Left unchanged when not set.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators:          []validator.String{stringvalidator.LengthAtLeast(1)},
			},
			"region": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The region the default connector group is assigned to. Left unchanged when not set. Microsoft Graph only allows a change while no connectors or applications are assigned. Values: `nam`, `eur`, `aus`, `asia`, `ind`, `japan`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Validators: []validator.String{
					// "japan" is returned by Graph but missing from the SDK enum and beta metadata.
					stringvalidator.OneOf("nam", "eur", "aus", "asia", "ind", "japan"),
				},
			},
			"connector_group_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The connector group type returned by Microsoft Graph, such as `applicationProxy`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"timeouts": commonschema.ResourceTimeouts(ctx),
		},
	}
}
