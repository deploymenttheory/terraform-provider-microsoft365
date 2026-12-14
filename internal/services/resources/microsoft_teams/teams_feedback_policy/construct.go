package teamsAdminAPIMicrosoftTeamsTeamsFeedbackPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsfeedbackpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_feedback_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsFeedbackPolicyResourceModel) (teamsfeedbackpolicy.Settings, []path.Path) {
	var settings teamsfeedbackpolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.UserInitiatedMode.IsNull() {
		convert.FrameworkToGraphString(plan.UserInitiatedMode, func(value *string) {
			settings.UserInitiatedMode = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("user_initiated_mode"))
		})
	}
	if !config.ReceiveSurveysMode.IsNull() {
		convert.FrameworkToGraphString(plan.ReceiveSurveysMode, func(value *string) {
			settings.ReceiveSurveysMode = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("receive_surveys_mode"))
		})
	}
	if !config.AllowScreenshotCollection.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowScreenshotCollection, func(value *bool) {
			settings.AllowScreenshotCollection = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("allow_screenshot_collection"))
		})
	}
	if !config.AllowEmailCollection.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowEmailCollection, func(value *bool) {
			settings.AllowEmailCollection = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("allow_email_collection"))
		})
	}
	if !config.AllowLogCollection.IsNull() {
		convert.FrameworkToGraphBool(plan.AllowLogCollection, func(value *bool) {
			settings.AllowLogCollection = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("allow_log_collection"))
		})
	}
	if !config.EnableFeatureSuggestions.IsNull() {
		convert.FrameworkToGraphBool(plan.EnableFeatureSuggestions, func(value *bool) {
			settings.EnableFeatureSuggestions = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("enable_feature_suggestions"))
		})
	}
	return settings, writtenPaths
}
