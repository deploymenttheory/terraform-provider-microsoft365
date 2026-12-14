package provider

import (
	"context"

	graphBetaSettingsCatalogConfigurationPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/device_management/graph_beta/settings_catalog_configuration_policy"
	graphBetaWindowsPlatformScript "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/device_management/graph_beta/windows_platform_script"
	graphBetaConditionalAccessPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/identity_and_access/graph_beta/conditional_access_policy"
	teamsAdminAPIAppPermissionPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_app_permission_policy"
	teamsAdminAPIEnhancedEncryptionPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_enhanced_encryption_policy"
	teamsAdminAPIFeedbackPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_feedback_policy"
	teamsAdminAPIMediaConnectivityPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_media_connectivity_policy"
	teamsAdminAPIMessagingPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_messaging_policy"
	teamsAdminAPINotificationAndFeedsPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_notification_and_feeds_policy"
	teamsAdminAPIShiftsPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_shifts_policy"
	teamsAdminAPIWorkLoadPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_work_load_policy"
	teamsAdminAPIWorkLocationDetectionPolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/microsoft_teams/teams_work_location_detection_policy"
	graphBetaUsersUser "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/list-resources/users/graph_beta/user"
	"github.com/hashicorp/terraform-plugin-framework/list"
	"github.com/hashicorp/terraform-plugin-framework/provider"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ provider.ProviderWithListResources = &M365Provider{}

// ListResources defines the list resources implemented in the provider.
//
// List resources enable the Terraform import workflow by allowing users to discover and query existing
// infrastructure that was not originally provisioned by Terraform. Users can add `list` blocks to their
// Terraform configuration to query their Microsoft 365 environment and identify resources that can be
// imported into Terraform management.
func (p *M365Provider) ListResources(_ context.Context) []func() list.ListResource {
	return []func() list.ListResource{
		// Graph Beta - Device Management list resources
		graphBetaSettingsCatalogConfigurationPolicy.NewSettingsCatalogListResource,
		graphBetaWindowsPlatformScript.NewWindowsPlatformScriptListResource,

		// Graph Beta - Identity and Access list resources
		graphBetaConditionalAccessPolicy.NewConditionalAccessPolicyListResource,

		// Graph Beta - Users list resources
		graphBetaUsersUser.NewUserListResource,

		// Microsoft Teams Admin API list resources
		teamsAdminAPIAppPermissionPolicy.NewTeamsAppPermissionPolicyListResource,
		teamsAdminAPIEnhancedEncryptionPolicy.NewTeamsEnhancedEncryptionPolicyListResource,
		teamsAdminAPIFeedbackPolicy.NewTeamsFeedbackPolicyListResource,
		teamsAdminAPIMediaConnectivityPolicy.NewTeamsMediaConnectivityPolicyListResource,
		teamsAdminAPIMessagingPolicy.NewTeamsMessagingPolicyListResource,
		teamsAdminAPINotificationAndFeedsPolicy.NewTeamsNotificationAndFeedsPolicyListResource,
		teamsAdminAPIShiftsPolicy.NewTeamsShiftsPolicyListResource,
		teamsAdminAPIWorkLoadPolicy.NewTeamsWorkLoadPolicyListResource,
		teamsAdminAPIWorkLocationDetectionPolicy.NewTeamsWorkLocationDetectionPolicyListResource,

		// Add microsoft 365 provider list resources here
	}
}
