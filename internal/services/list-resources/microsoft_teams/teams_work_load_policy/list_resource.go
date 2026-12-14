package teamsAdminAPIMicrosoftTeamsTeamsWorkLoadPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	teamsworkloadpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_load_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
)

// ListResourceName is the Terraform type name shared with the managed policy.
const ListResourceName = "microsoft365_teams_admin_api_microsoft_teams_teams_work_load_policy"

var (
	// Basic list resource interface (list operations)
	_ list.ListResource = &TeamsWorkLoadPolicyListResource{}

	// Allows the list resource to be configured with the provider client
	_ list.ListResourceWithConfigure = &TeamsWorkLoadPolicyListResource{}
)

// TeamsWorkLoadPolicyListResource lists Teams workload policies through the Teams Admin API.
type TeamsWorkLoadPolicyListResource struct {
	client *teamsworkloadpolicy.Service
}

// NewTeamsWorkLoadPolicyListResource returns the list resource registered by the provider.
func NewTeamsWorkLoadPolicyListResource() list.ListResource {
	return &TeamsWorkLoadPolicyListResource{}
}

// Metadata returns the list resource type name.
func (r *TeamsWorkLoadPolicyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ListResourceName
}

// Configure sets the client for the list resource.
func (r *TeamsWorkLoadPolicyListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ListResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsWorkLoadPolicies
	}
}

// ListResourceConfigSchema defines the schema for the list resource configuration.
func (r *TeamsWorkLoadPolicyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists custom Teams workload policies through the Teams Admin API. " +
			"Use `terraform query` to discover the full `Tag:<name>` identities for import.",
	}
}
