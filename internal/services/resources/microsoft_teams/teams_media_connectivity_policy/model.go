package teamsAdminAPIMicrosoftTeamsTeamsMediaConnectivityPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TeamsMediaConnectivityPolicyResourceModel stores the custom policy identity, settings, and operation timeouts.
type TeamsMediaConnectivityPolicyResourceModel struct {
	ID               types.String   `tfsdk:"id"`
	Name             types.String   `tfsdk:"name"`
	DirectConnection types.String   `tfsdk:"direct_connection"`
	Timeouts         timeouts.Value `tfsdk:"timeouts"`
}
