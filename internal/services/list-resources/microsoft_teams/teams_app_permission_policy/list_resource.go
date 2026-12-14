package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/deploymenttheory/go-sdk-msteams/msteams"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
)

// ListResourceName is the Terraform type name shared with the managed policy.
const ListResourceName = "microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy"

var (
	// Basic list resource interface (list operations)
	_ list.ListResource = &TeamsAppPermissionPolicyListResource{}

	// Allows the list resource to be configured with the provider client
	_ list.ListResourceWithConfigure = &TeamsAppPermissionPolicyListResource{}
)

// TeamsAppPermissionPolicyListResource lists Teams app permission policies through the Teams Admin API.
type TeamsAppPermissionPolicyListResource struct {
	client *msteams.Client
}

// NewTeamsAppPermissionPolicyListResource returns the list resource registered by the provider.
func NewTeamsAppPermissionPolicyListResource() list.ListResource {
	return &TeamsAppPermissionPolicyListResource{}
}

// Metadata returns the list resource type name.
func (r *TeamsAppPermissionPolicyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ListResourceName
}

// Configure sets the client for the list resource.
func (r *TeamsAppPermissionPolicyListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = client.SetTeamsClientForResource(ctx, req, resp, ListResourceName)
}

// ListResourceConfigSchema defines the schema for the list resource configuration.
func (r *TeamsAppPermissionPolicyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists custom Teams app permission policies through the Teams Admin API. " +
			"Use `terraform query` to discover the full `Tag:<name>` identities for import.",
	}
}
