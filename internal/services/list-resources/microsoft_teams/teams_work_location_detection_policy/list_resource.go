package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	teamsworklocationdetectionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_location_detection_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
)

// ListResourceName is the Terraform type name shared with the managed policy.
const ListResourceName = "microsoft365_teams_admin_api_microsoft_teams_teams_work_location_detection_policy"

var (
	// Basic list resource interface (list operations)
	_ list.ListResource = &TeamsWorkLocationDetectionPolicyListResource{}

	// Allows the list resource to be configured with the provider client
	_ list.ListResourceWithConfigure = &TeamsWorkLocationDetectionPolicyListResource{}
)

// TeamsWorkLocationDetectionPolicyListResource lists Teams work location detection policies through the Teams Admin API.
type TeamsWorkLocationDetectionPolicyListResource struct {
	client *teamsworklocationdetectionpolicy.Service
}

// NewTeamsWorkLocationDetectionPolicyListResource returns the list resource registered by the provider.
func NewTeamsWorkLocationDetectionPolicyListResource() list.ListResource {
	return &TeamsWorkLocationDetectionPolicyListResource{}
}

// Metadata returns the list resource type name.
func (r *TeamsWorkLocationDetectionPolicyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ListResourceName
}

// Configure sets the client for the list resource.
func (r *TeamsWorkLocationDetectionPolicyListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ListResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsWorkLocationDetectionPolicies
	}
}

// ListResourceConfigSchema defines the schema for the list resource configuration.
func (r *TeamsWorkLocationDetectionPolicyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists custom Teams work location detection policies through the Teams Admin API. " +
			"Use `terraform query` to discover the full `Tag:<name>` identities for import.",
	}
}
