package graphBetaApplicationsOnPremisesConnectorGroup

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/boolvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/constants"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	DataSourceName = "microsoft365_graph_beta_applications_on_premises_connector_group"
	ReadTimeout    = 180
)

var (
	_ datasource.DataSource                     = &OnPremisesConnectorGroupDataSource{}
	_ datasource.DataSourceWithConfigure        = &OnPremisesConnectorGroupDataSource{}
	_ datasource.DataSourceWithConfigValidators = &OnPremisesConnectorGroupDataSource{}
)

func NewOnPremisesConnectorGroupDataSource() datasource.DataSource {
	return &OnPremisesConnectorGroupDataSource{
		// Learn lists only delegated Directory.ReadWrite.All, but app-only reads were verified live with
		// Directory.Read.All, Directory.ReadWrite.All or OnPremisesPublishingProfiles.ReadWrite.All.
		ReadPermissions: []string{
			"Directory.Read.All",
		},
		ResourcePath: "/onPremisesPublishingProfiles/applicationProxy/connectorGroups",
	}
}

type OnPremisesConnectorGroupDataSource struct {
	client          *msgraphbetasdk.GraphServiceClient
	ReadPermissions []string
	ResourcePath    string
}

func (d *OnPremisesConnectorGroupDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = DataSourceName
}

func (d *OnPremisesConnectorGroupDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = client.SetGraphBetaClientForDataSource(ctx, req, resp, DataSourceName)
}

func (d *OnPremisesConnectorGroupDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
			path.MatchRoot("is_default"),
		),
	}
}

func (d *OnPremisesConnectorGroupDataSource) Schema(ctx context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves a Microsoft Entra Application Proxy connector group using the Microsoft Graph beta `/onPremisesPublishingProfiles/applicationProxy/connectorGroups` endpoint. " +
			"Look up a connector group by `id` or `name`, or set `is_default = true` to retrieve the system-managed tenant default connector group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The unique identifier of the connector group, returned in the lowercase form Graph uses. Exactly one of `id`, `name`, or `is_default` must be specified.",
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(constants.GuidRegex),
						"must be a valid GUID in the format 00000000-0000-0000-0000-000000000000",
					),
				},
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name of the connector group. The match is case-insensitive, as Microsoft Graph keeps connector group names unique regardless of case, and the name is returned as stored in Graph. Exactly one of `id`, `name`, or `is_default` must be specified.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"is_default": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether this is the tenant default connector group. Set to `true` to look up the default connector group; `false` is not a valid lookup value. Exactly one of `id`, `name`, or `is_default` must be specified.",
				Validators: []validator.Bool{
					boolvalidator.Equals(true),
				},
			},
			"region": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The region the connector group is assigned to and optimizes traffic for, such as `nam`, `eur`, `aus`, `asia` or `ind`. The value is preserved as returned by Microsoft Graph, including values such as `japan` that are not listed in Microsoft Graph beta metadata.",
			},
			"connector_group_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The connector group type returned by Microsoft Graph, such as `applicationProxy`.",
			},
			"timeouts": commonschema.DatasourceTimeouts(ctx),
		},
	}
}
