package teamsAdminAPIMicrosoftTeamsTeamsFeedbackPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	teamsfeedbackpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_feedback_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
)

// ListResourceName is the Terraform type name shared with the managed policy.
const ListResourceName = "microsoft365_teams_admin_api_microsoft_teams_teams_feedback_policy"

var (
	// Basic list resource interface (list operations)
	_ list.ListResource = &TeamsFeedbackPolicyListResource{}

	// Allows the list resource to be configured with the provider client
	_ list.ListResourceWithConfigure = &TeamsFeedbackPolicyListResource{}
)

// TeamsFeedbackPolicyListResource lists Teams feedback policies through the Teams Admin API.
type TeamsFeedbackPolicyListResource struct {
	client *teamsfeedbackpolicy.Service
}

// NewTeamsFeedbackPolicyListResource returns the list resource registered by the provider.
func NewTeamsFeedbackPolicyListResource() list.ListResource {
	return &TeamsFeedbackPolicyListResource{}
}

// Metadata returns the list resource type name.
func (r *TeamsFeedbackPolicyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ListResourceName
}

// Configure sets the client for the list resource.
func (r *TeamsFeedbackPolicyListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ListResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsFeedbackPolicies
	}
}

// ListResourceConfigSchema defines the schema for the list resource configuration.
func (r *TeamsFeedbackPolicyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists custom Teams feedback policies through the Teams Admin API. " +
			"Use `terraform query` to discover the full `Tag:<name>` identities for import.",
	}
}
