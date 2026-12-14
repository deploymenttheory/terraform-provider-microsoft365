package teamsAdminAPIMicrosoftTeamsTeamsMediaConnectivityPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsmediaconnectivitypolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_media_connectivity_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsMediaConnectivityPolicyResourceModel) (teamsmediaconnectivitypolicy.Settings, []path.Path) {
	var settings teamsmediaconnectivitypolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.DirectConnection.IsNull() {
		convert.FrameworkToGraphString(plan.DirectConnection, func(value *string) {
			settings.DirectConnection = policy.Set(*value)
			writtenPaths = append(writtenPaths, path.Root("direct_connection"))
		})
	}
	return settings, writtenPaths
}
