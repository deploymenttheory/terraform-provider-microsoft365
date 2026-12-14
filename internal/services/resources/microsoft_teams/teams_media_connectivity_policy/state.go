package teamsAdminAPIMicrosoftTeamsTeamsMediaConnectivityPolicy

import (
	teamsmediaconnectivitypolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_media_connectivity_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsMediaConnectivityPolicyResourceModel, remote *teamsmediaconnectivitypolicy.Policy) {
	state.DirectConnection = convert.GraphToFrameworkString(remote.DirectConnection)
}
