package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsnotificationandfeedspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_notification_and_feeds_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsNotificationAndFeedsPolicyResourceModel) (teamsnotificationandfeedspolicy.Settings, []path.Path) {
	var settings teamsnotificationandfeedspolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.Description.IsNull() {
		convert.FrameworkToGraphString(plan.Description, func(value *string) {
			settings.Description = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("description"))
		})
	}
	if !config.SuggestedFeedsEnabledType.IsNull() {
		convert.FrameworkToGraphString(plan.SuggestedFeedsEnabledType, func(value *string) {
			settings.SuggestedFeedsEnabledType = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("suggested_feeds_enabled_type"))
		})
	}
	if !config.TrendingFeedsEnabledType.IsNull() {
		convert.FrameworkToGraphString(plan.TrendingFeedsEnabledType, func(value *string) {
			settings.TrendingFeedsEnabledType = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("trending_feeds_enabled_type"))
		})
	}
	return settings, writtenPaths
}
