package teamsAdminAPIMicrosoftTeamsTeamsWorkLocationDetectionPolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"

	resourcelevel "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/validate/resource"
)

// ConfigValidators returns the resource-level configuration validators.
func (r *TeamsWorkLocationDetectionPolicyResource) ConfigValidators(_ context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcelevel.TeamsAdminApiPolicyName(),
	}
}
