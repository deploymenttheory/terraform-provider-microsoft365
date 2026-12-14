package teamsAdminAPIMicrosoftTeamsTeamsEnhancedEncryptionPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework/path"

	teamsenhancedencryptionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_enhanced_encryption_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK request and identifies the values to check during read-back.
func constructResource(config, plan TeamsEnhancedEncryptionPolicyResourceModel) (teamsenhancedencryptionpolicy.Settings, []path.Path) {
	var settings teamsenhancedencryptionpolicy.Settings
	var writtenPaths []path.Path

	// Optional settings can have known plan values supplied by state even when omitted from HCL.
	if !config.Description.IsNull() {
		convert.FrameworkToGraphString(plan.Description, func(value *string) {
			settings.Description = value
			writtenPaths = append(writtenPaths, path.Root("description"))
		})
	}
	if !config.CallingEndToEndEncryptionEnabledType.IsNull() {
		convert.FrameworkToGraphString(plan.CallingEndToEndEncryptionEnabledType, func(value *string) {
			settings.CallingEndToEndEncryptionEnabledType = value
			writtenPaths = append(writtenPaths, path.Root("calling_end_to_end_encryption_enabled_type"))
		})
	}
	if !config.MeetingEndToEndEncryption.IsNull() {
		convert.FrameworkToGraphString(plan.MeetingEndToEndEncryption, func(value *string) {
			settings.MeetingEndToEndEncryption = value
			writtenPaths = append(writtenPaths, path.Root("meeting_end_to_end_encryption"))
		})
	}
	return settings, writtenPaths
}
