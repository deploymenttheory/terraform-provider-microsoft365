package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsworklocationdetectionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_work_location_detection_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsWorkLocationDetectionPolicyResourceModel) (teamsworklocationdetectionpolicy.Settings, []path.Path) {
	var settings teamsworklocationdetectionpolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.EnableWorkLocationDetection.IsNull() {
		convert.FrameworkToGraphBool(plan.EnableWorkLocationDetection, func(value *bool) {
			settings.EnableWorkLocationDetection = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("enable_work_location_detection"))
		})
	}
	if !config.UserSettingsDefault.IsNull() {
		convert.FrameworkToGraphString(plan.UserSettingsDefault, func(value *string) {
			settings.UserSettingsDefault = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("user_settings_default"))
		})
	}
	return settings, writtenPaths
}
