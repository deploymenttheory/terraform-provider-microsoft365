package teamsAdminAPIMicrosoftTeamsTeamsFeedbackPolicy

import (
	teamsfeedbackpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_feedback_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsFeedbackPolicyResourceModel, remote *teamsfeedbackpolicy.Policy) {
	state.UserInitiatedMode = convert.GraphToFrameworkString(remote.UserInitiatedMode)
	state.ReceiveSurveysMode = convert.GraphToFrameworkString(remote.ReceiveSurveysMode)
	state.AllowScreenshotCollection = convert.GraphToFrameworkBool(remote.AllowScreenshotCollection)
	state.AllowEmailCollection = convert.GraphToFrameworkBool(remote.AllowEmailCollection)
	state.AllowLogCollection = convert.GraphToFrameworkBool(remote.AllowLogCollection)
	state.EnableFeatureSuggestions = convert.GraphToFrameworkBool(remote.EnableFeatureSuggestions)
}
