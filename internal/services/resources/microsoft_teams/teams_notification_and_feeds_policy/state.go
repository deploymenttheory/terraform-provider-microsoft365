package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy

import (
	teamsnotificationandfeedspolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_notification_and_feeds_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsNotificationAndFeedsPolicyResourceModel, remote *teamsnotificationandfeedspolicy.Policy) {
	state.Description = convert.GraphToFrameworkString(remote.Description)
	state.SuggestedFeedsEnabledType = convert.GraphToFrameworkString(remote.SuggestedFeedsEnabledType)
	state.TrendingFeedsEnabledType = convert.GraphToFrameworkString(remote.TrendingFeedsEnabledType)
}
