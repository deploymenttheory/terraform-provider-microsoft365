package teamsAdminAPIMicrosoftTeamsTeamsWorkLoadPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	teamsworkloadpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_load_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsWorkLoadPolicyResourceModel) (teamsworkloadpolicy.Settings, []path.Path) {
	var settings teamsworkloadpolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.Description.IsNull() {
		convert.FrameworkToGraphString(plan.Description, func(value *string) {
			settings.Description = value
			writtenPaths = append(writtenPaths, path.Root("description"))
		})
	}
	if !config.AllowCalling.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowCalling, func(value *bool) {
			settings.AllowCalling = value
			writtenPaths = append(writtenPaths, path.Root("allow_calling"))
		})
	}
	if !config.AllowCallingPinned.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowCallingPinned, func(value *bool) {
			settings.AllowCallingPinned = value
			writtenPaths = append(writtenPaths, path.Root("allow_calling_pinned"))
		})
	}
	if !config.AllowMeeting.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowMeeting, func(value *bool) {
			settings.AllowMeeting = value
			writtenPaths = append(writtenPaths, path.Root("allow_meeting"))
		})
	}
	if !config.AllowMeetingPinned.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowMeetingPinned, func(value *bool) {
			settings.AllowMeetingPinned = value
			writtenPaths = append(writtenPaths, path.Root("allow_meeting_pinned"))
		})
	}
	if !config.AllowMessaging.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowMessaging, func(value *bool) {
			settings.AllowMessaging = value
			writtenPaths = append(writtenPaths, path.Root("allow_messaging"))
		})
	}
	if !config.AllowMessagingPinned.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowMessagingPinned, func(value *bool) {
			settings.AllowMessagingPinned = value
			writtenPaths = append(writtenPaths, path.Root("allow_messaging_pinned"))
		})
	}
	return settings, writtenPaths
}
