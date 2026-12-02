package graphBetaNetworkSecureEnterpriseBrowser

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	msgraphbetasdk "github.com/microsoftgraph/msgraph-beta-sdk-go"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	commonschema "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/schema"
)

const (
	ResourceName  = "microsoft365_graph_beta_identity_and_access_network_secure_enterprise_browser"
	singletonID   = "secureEnterpriseBrowserConfig"
	CreateTimeout = 180
	ReadTimeout   = 180
	UpdateTimeout = 180
	DeleteTimeout = 180
)

var (
	_ resource.Resource                = &NetworkSecureEnterpriseBrowserResource{}
	_ resource.ResourceWithConfigure   = &NetworkSecureEnterpriseBrowserResource{}
	_ resource.ResourceWithImportState = &NetworkSecureEnterpriseBrowserResource{}
)

// NetworkSecureEnterpriseBrowserResource manages the Global Secure Access with Microsoft Edge settings.
type NetworkSecureEnterpriseBrowserResource struct {
	client           *msgraphbetasdk.GraphServiceClient
	ReadPermissions  []string
	WritePermissions []string
	ResourcePath     string
}

func NewNetworkSecureEnterpriseBrowserResource() resource.Resource {
	return &NetworkSecureEnterpriseBrowserResource{
		ReadPermissions:  []string{"NetworkAccess.ReadWrite.All"},
		WritePermissions: []string{"NetworkAccess.ReadWrite.All"},
		ResourcePath:     "/networkAccess/secureEnterpriseBrowserConfig",
	}
}

func (r *NetworkSecureEnterpriseBrowserResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ResourceName
}

func (r *NetworkSecureEnterpriseBrowserResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = client.SetGraphBetaClientForResource(ctx, req, resp, ResourceName)
}

func (r *NetworkSecureEnterpriseBrowserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != singletonID {
		resp.Diagnostics.AddError("Invalid import ID", "Use "+singletonID+" to import the tenant singleton.")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func accessAttribute(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether the setting is on.",
			},
		},
	}
}

func (r *NetworkSecureEnterpriseBrowserResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the tenant's Global Secure Access with Microsoft Edge settings (preview) using `/networkAccess/secureEnterpriseBrowserConfig`. " +
			"Apply updates the existing settings; destroy removes the resource from state and leaves the settings unchanged.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed singleton identifier `secureEnterpriseBrowserConfig`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"internet_access": accessAttribute("Internet Access with Microsoft Edge. Covers internet and Microsoft 365 traffic."),
			"private_access":  accessAttribute("Private Access with Microsoft Edge."),
			"timeouts":        commonschema.ResourceTimeouts(ctx),
		},
	}
}
