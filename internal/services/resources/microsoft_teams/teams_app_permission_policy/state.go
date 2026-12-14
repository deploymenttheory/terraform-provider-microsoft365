package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"context"

	teamsapppermissionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform maps a Teams app permission policy to Terraform state.
func MapRemoteStateToTerraform(ctx context.Context, state *TeamsAppPermissionPolicyResourceModel, remote *teamsapppermissionpolicy.Policy) {
	state.Description = convert.GraphToFrameworkString(remote.Description)
	state.DefaultCatalogAppsType = convert.GraphToFrameworkString(remote.DefaultCatalogAppsType)
	state.GlobalCatalogAppsType = convert.GraphToFrameworkString(remote.GlobalCatalogAppsType)
	state.PrivateCatalogAppsType = convert.GraphToFrameworkString(remote.PrivateCatalogAppsType)
	state.DefaultCatalogApps = convert.GraphToFrameworkStringSetPreserveEmpty(ctx, catalogAppIDs(remote.DefaultCatalogApps))
	state.GlobalCatalogApps = convert.GraphToFrameworkStringSetPreserveEmpty(ctx, catalogAppIDs(remote.GlobalCatalogApps))
	state.PrivateCatalogApps = convert.GraphToFrameworkStringSetPreserveEmpty(ctx, catalogAppIDs(remote.PrivateCatalogApps))
}

func catalogAppIDs(apps []*teamsapppermissionpolicy.CatalogApp) []string {
	ids := make([]string, 0, len(apps))
	seen := make(map[string]struct{}, len(apps))
	for _, app := range apps {
		if app == nil || app.ID == nil || *app.ID == "" {
			continue
		}
		id := *app.ID
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}
