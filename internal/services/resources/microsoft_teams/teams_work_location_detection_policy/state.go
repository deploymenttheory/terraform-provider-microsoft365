package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	teamsworklocationdetectionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_location_detection_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsWorkLocationDetectionPolicyResourceModel, remote *teamsworklocationdetectionpolicy.Policy) {
	state.EnableWorkLocationDetection = convert.GraphToFrameworkBool(remote.EnableWorkLocationDetection)
	state.UserSettingsDefault = convert.GraphToFrameworkString(remote.UserSettingsDefault)
}
