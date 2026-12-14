package teamsAdminAPIMicrosoftTeamsTeamsNotificationAndFeedsPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsNotificationAndFeedsPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsNotificationAndFeedsPolicyResourceModel struct {
	ID                        types.String   `tfsdk:"id"`
	Name                      types.String   `tfsdk:"name"`
	Description               types.String   `tfsdk:"description"`
	SuggestedFeedsEnabledType types.String   `tfsdk:"suggested_feeds_enabled_type"`
	TrendingFeedsEnabledType  types.String   `tfsdk:"trending_feeds_enabled_type"`
	Timeouts                  timeouts.Value `tfsdk:"timeouts"`
}
