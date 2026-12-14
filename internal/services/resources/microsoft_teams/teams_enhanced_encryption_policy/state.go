package teamsAdminAPIMicrosoftTeamsTeamsEnhancedEncryptionPolicy

import (
	teamsenhancedencryptionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_enhanced_encryption_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform records the policy settings returned by Teams.
func MapRemoteStateToTerraform(state *TeamsEnhancedEncryptionPolicyResourceModel, remote *teamsenhancedencryptionpolicy.Policy) {
	state.Description = convert.GraphToFrameworkString(remote.Description)
	state.CallingEndToEndEncryptionEnabledType = convert.GraphToFrameworkString(remote.CallingEndToEndEncryptionEnabledType)
	state.MeetingEndToEndEncryption = convert.GraphToFrameworkString(remote.MeetingEndToEndEncryption)
}
