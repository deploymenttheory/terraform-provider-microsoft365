package teamsAdminAPIMicrosoftTeamsTeamsWorkLoadPolicy

import (
	teamsworkloadpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_load_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsWorkLoadPolicyResourceModel, remote *teamsworkloadpolicy.Policy) {
	state.Description = convert.GraphToFrameworkString(remote.Description)
	state.AllowCalling = convert.GraphToFrameworkBool(remote.AllowCalling)
	state.AllowCallingPinned = convert.GraphToFrameworkBool(remote.AllowCallingPinned)
	state.AllowMeeting = convert.GraphToFrameworkBool(remote.AllowMeeting)
	state.AllowMeetingPinned = convert.GraphToFrameworkBool(remote.AllowMeetingPinned)
	state.AllowMessaging = convert.GraphToFrameworkBool(remote.AllowMessaging)
	state.AllowMessagingPinned = convert.GraphToFrameworkBool(remote.AllowMessagingPinned)
}
