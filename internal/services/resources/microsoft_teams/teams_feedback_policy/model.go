package teamsAdminAPIMicrosoftTeamsTeamsFeedbackPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsFeedbackPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsFeedbackPolicyResourceModel struct {
	ID                        types.String   `tfsdk:"id"`
	Name                      types.String   `tfsdk:"name"`
	UserInitiatedMode         types.String   `tfsdk:"user_initiated_mode"`
	ReceiveSurveysMode        types.String   `tfsdk:"receive_surveys_mode"`
	AllowScreenshotCollection types.Bool     `tfsdk:"allow_screenshot_collection"`
	AllowEmailCollection      types.Bool     `tfsdk:"allow_email_collection"`
	AllowLogCollection        types.Bool     `tfsdk:"allow_log_collection"`
	EnableFeatureSuggestions  types.Bool     `tfsdk:"enable_feature_suggestions"`
	Timeouts                  timeouts.Value `tfsdk:"timeouts"`
}
