package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	teamsworklocationdetectionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_location_detection_policy"
	sharedmodels "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/shared_models/graph_beta"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/attribute"
	managedpolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/microsoft_teams/teams_work_location_detection_policy"
)

// List handles the List operation for Microsoft Teams work location detection policy resources.
//
// Operation: Retrieves custom policies and streams their names and import identities
// API Calls:
//   - GET /Skype.Policy/configurations/TeamsWorkLocationDetectionPolicy
//
// Reference: https://github.com/deploymenttheory/go-sdk-msteams/blob/v0.3.1/msteams/teams_admin_api/teams_work_location_detection_policy/api_docs.md
func (r *TeamsWorkLocationDetectionPolicyListResource) List(ctx context.Context, req list.ListRequest, stream *list.ListResultsStream) {
	items, _, err := r.client.
		TeamsAdminAPI.
		TeamsWorkLocationDetectionPolicies.
		List(ctx)
	if err != nil {
		result := req.NewListResult(ctx)
		result.Diagnostics.AddError("Error listing Teams work location detection policies", err.Error())
		stream.Results = list.ListResultsStreamDiagnostics(result.Diagnostics)
		return
	}

	stream.Results = streamResults(ctx, req, items)
}

// streamResults processes Teams Admin API policies and streams them as list results.
// It sets the policy name and import identity and includes the settings when requested.
func streamResults(ctx context.Context, req list.ListRequest, items []*teamsworklocationdetectionpolicy.Policy) func(push func(list.ListResult) bool) {
	return func(push func(list.ListResult) bool) {
		var count int64
		for _, item := range items {
			if item == nil || item.Identity == nil {
				continue
			}
			id := *item.Identity
			name, ok := attribute.TeamsAdminApiPolicyNameFromIdentity(id)
			if !ok {
				continue
			}

			result := req.NewListResult(ctx)
			result.DisplayName = name
			result.Diagnostics.Append(result.Identity.Set(ctx, sharedmodels.ResourceIdentity{ID: id})...)
			if req.IncludeResource && !result.Diagnostics.HasError() {
				state := managedpolicy.TeamsWorkLocationDetectionPolicyResourceModel{
					ID:   types.StringValue(id),
					Name: types.StringValue(name),
				}
				result.Diagnostics.Append(result.Resource.GetAttribute(ctx, path.Root("timeouts"), &state.Timeouts)...)
				if !result.Diagnostics.HasError() {
					managedpolicy.MapRemoteStateToTerraform(&state, item)
					result.Diagnostics.Append(result.Resource.Set(ctx, &state)...)
				}
			}

			count++
			if !push(result) || (req.Limit > 0 && count == req.Limit) {
				return
			}
		}
	}
}
