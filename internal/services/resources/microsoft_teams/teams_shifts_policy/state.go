package teamsAdminAPIMicrosoftTeamsTeamsShiftsPolicy

import (
	teamsshiftspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_shifts_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsShiftsPolicyResourceModel, remote *teamsshiftspolicy.Policy) {
	state.ShiftNoticeFrequency = convert.GraphToFrameworkString(remote.ShiftNoticeFrequency)
	state.ShiftNoticeMessageType = convert.GraphToFrameworkString(remote.ShiftNoticeMessageType)
	state.ShiftNoticeMessageCustom = convert.GraphToFrameworkString(remote.ShiftNoticeMessageCustom)
	state.AccessType = convert.GraphToFrameworkString(remote.AccessType)
	state.AccessGracePeriodMinutes = convert.GraphToFrameworkInt64(remote.AccessGracePeriodMinutes)
	state.EnableScheduleOwnerPermissions = convert.GraphToFrameworkBool(remote.EnableScheduleOwnerPermissions)
}
