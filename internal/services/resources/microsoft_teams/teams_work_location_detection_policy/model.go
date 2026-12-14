package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsWorkLocationDetectionPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsWorkLocationDetectionPolicyResourceModel struct {
	ID                          types.String   `tfsdk:"id"`
	Name                        types.String   `tfsdk:"name"`
	EnableWorkLocationDetection types.Bool     `tfsdk:"enable_work_location_detection"`
	UserSettingsDefault         types.String   `tfsdk:"user_settings_default"`
	Timeouts                    timeouts.Value `tfsdk:"timeouts"`
}
