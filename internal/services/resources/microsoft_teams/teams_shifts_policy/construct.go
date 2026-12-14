package teamsAdminAPIMicrosoftTeamsTeamsShiftsPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsshiftspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_shifts_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsShiftsPolicyResourceModel) (teamsshiftspolicy.Settings, []path.Path) {
	var settings teamsshiftspolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.ShiftNoticeFrequency.IsNull() {
		convert.FrameworkToGraphString(plan.ShiftNoticeFrequency, func(value *string) {
			settings.ShiftNoticeFrequency = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("shift_notice_frequency"))
		})
	}
	if !config.ShiftNoticeMessageType.IsNull() {
		convert.FrameworkToGraphString(plan.ShiftNoticeMessageType, func(value *string) {
			settings.ShiftNoticeMessageType = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("shift_notice_message_type"))
		})
	}
	if !config.ShiftNoticeMessageCustom.IsNull() {
		convert.FrameworkToGraphString(plan.ShiftNoticeMessageCustom, func(value *string) {
			settings.ShiftNoticeMessageCustom = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("shift_notice_message_custom"))
		})
	}
	if !config.AccessType.IsNull() {
		convert.FrameworkToGraphString(plan.AccessType, func(value *string) {
			settings.AccessType = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("access_type"))
		})
	}
	if !config.AccessGracePeriodMinutes.IsNull() {
		convert.FrameworkToGraphInt64(plan.AccessGracePeriodMinutes, func(value *int64) {
			settings.AccessGracePeriodMinutes = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("access_grace_period_minutes"))
		})
	}
	if !config.EnableScheduleOwnerPermissions.IsNull() {
		convert.FrameworkToGraphBool(plan.EnableScheduleOwnerPermissions, func(value *bool) {
			settings.EnableScheduleOwnerPermissions = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("enable_schedule_owner_permissions"))
		})
	}
	return settings, writtenPaths
}
