package teamsAdminAPIMicrosoftTeamsTeamsWorkLoadPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsWorkLoadPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsWorkLoadPolicyResourceModel struct {
	ID                   types.String   `tfsdk:"id"`
	Name                 types.String   `tfsdk:"name"`
	Description          types.String   `tfsdk:"description"`
	AllowCalling         types.Bool     `tfsdk:"allow_calling"`
	AllowCallingPinned   types.Bool     `tfsdk:"allow_calling_pinned"`
	AllowMeeting         types.Bool     `tfsdk:"allow_meeting"`
	AllowMeetingPinned   types.Bool     `tfsdk:"allow_meeting_pinned"`
	AllowMessaging       types.Bool     `tfsdk:"allow_messaging"`
	AllowMessagingPinned types.Bool     `tfsdk:"allow_messaging_pinned"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
}
