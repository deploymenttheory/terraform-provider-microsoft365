package teamsAdminAPIMicrosoftTeamsTeamsEnhancedEncryptionPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsEnhancedEncryptionPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsEnhancedEncryptionPolicyResourceModel struct {
	ID                                   types.String   `tfsdk:"id"`
	Name                                 types.String   `tfsdk:"name"`
	Description                          types.String   `tfsdk:"description"`
	CallingEndToEndEncryptionEnabledType types.String   `tfsdk:"calling_end_to_end_encryption_enabled_type"`
	MeetingEndToEndEncryption            types.String   `tfsdk:"meeting_end_to_end_encryption"`
	Timeouts                             timeouts.Value `tfsdk:"timeouts"`
}
