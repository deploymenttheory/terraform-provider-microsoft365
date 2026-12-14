package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	listschema "github.com/hashicorp/terraform-plugin-framework/list/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	teamsnotificationandfeedspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_notification_and_feeds_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/client"
)

// ListResourceName is the Terraform type name shared with the managed policy.
const ListResourceName = "microsoft365_teams_admin_api_microsoft_teams_teams_notification_and_feeds_policy"

var (
	// Basic list resource interface (list operations)
	_ list.ListResource = &TeamsNotificationAndFeedsPolicyListResource{}

	// Allows the list resource to be configured with the provider client
	_ list.ListResourceWithConfigure = &TeamsNotificationAndFeedsPolicyListResource{}
)

// TeamsNotificationAndFeedsPolicyListResource lists Teams notification and feeds policies through the Teams Admin API.
type TeamsNotificationAndFeedsPolicyListResource struct {
	client *teamsnotificationandfeedspolicy.Service
}

// NewTeamsNotificationAndFeedsPolicyListResource returns the list resource registered by the provider.
func NewTeamsNotificationAndFeedsPolicyListResource() list.ListResource {
	return &TeamsNotificationAndFeedsPolicyListResource{}
}

// Metadata returns the list resource type name.
func (r *TeamsNotificationAndFeedsPolicyListResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = ListResourceName
}

// Configure sets the client for the list resource.
func (r *TeamsNotificationAndFeedsPolicyListResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if sdk := client.SetTeamsClientForResource(ctx, req, resp, ListResourceName); sdk != nil {
		r.client = sdk.TeamsAdminAPI.TeamsNotificationAndFeedsPolicies
	}
}

// ListResourceConfigSchema defines the schema for the list resource configuration.
func (r *TeamsNotificationAndFeedsPolicyListResource) ListResourceConfigSchema(_ context.Context, _ list.ListResourceSchemaRequest, resp *list.ListResourceSchemaResponse) {
	resp.Schema = listschema.Schema{
		MarkdownDescription: "Lists custom Teams notification and feeds policies through the Teams Admin API. " +
			"Use `terraform query` to discover the full `Tag:<name>` identities for import.",
	}
}
