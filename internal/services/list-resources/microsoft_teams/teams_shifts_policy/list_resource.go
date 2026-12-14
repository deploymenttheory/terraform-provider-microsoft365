package teamsAdminAPIMicrosoftTeamsTeamsShiftsPolicy

import (
	"context"

	teamsshiftspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_shifts_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// ListResourceName is the Terraform type name shared with the managed policy.
const ListResourceName = "microsoft365_teams_admin_api_microsoft_teams_teams_shifts_policy"

var (
	// Basic list resource interface (list operations)
	_ list.ListResource = &TeamsShiftsPolicyListResource{}

	// Allows the list resource to be configured with the provider client
	_ list.ListResourceWithConfigure = &TeamsShiftsPolicyListResource{}
)

// TeamsShiftsPolicyListResource lists Teams Shifts policies through the Teams Admin API.
type TeamsShiftsPolicyListResource struct {
	client *teamsshiftspolicy.Service
}

// NewTeamsShiftsPolicyListResource returns the list resource registered by the provider.
func NewTeamsShiftsPolicyListResource() list.ListResource {
	return &TeamsShiftsPolicyListResource{}
}

// Metadata returns the list resource type name.
func (r *TeamsShiftsPolicyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ListResourceName
}

// Configure sets the client for the list resource.
func (r *TeamsShiftsPolicyListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ListResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsShiftsPolicies
	}
}

// ListResourceConfigSchema defines the schema for the list resource configuration.
func (r *TeamsShiftsPolicyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists custom Teams Shifts policies through the Teams Admin API. " +
			"Use `terraform query` to discover the full `Tag:<name>` identities for import.",
	}
}
