package teamsAdminAPIMicrosoftTeamsTeamsShiftsPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsShiftsPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsShiftsPolicyResourceModel struct {
	ID                             types.String   `tfsdk:"id"`
	Name                           types.String   `tfsdk:"name"`
	ShiftNoticeFrequency           types.String   `tfsdk:"shift_notice_frequency"`
	ShiftNoticeMessageType         types.String   `tfsdk:"shift_notice_message_type"`
	ShiftNoticeMessageCustom       types.String   `tfsdk:"shift_notice_message_custom"`
	AccessType                     types.String   `tfsdk:"access_type"`
	AccessGracePeriodMinutes       types.Int64    `tfsdk:"access_grace_period_minutes"`
	EnableScheduleOwnerPermissions types.Bool     `tfsdk:"enable_schedule_owner_permissions"`
	Timeouts                       timeouts.Value `tfsdk:"timeouts"`
}
