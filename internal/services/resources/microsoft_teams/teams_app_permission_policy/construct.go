package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"context"
	"slices"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/policy"
	teamsapppermissionpolicy "github.com/deploymenttheory/go-sdk-msteams/msteams/teams_admin_api/teams_app_permission_policy"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the SDK settings and records the attributes sent in the write.
func constructResource(ctx context.Context, config, plan, state TeamsAppPermissionPolicyResourceModel) (teamsapppermissionpolicy.Settings, []path.Path, diag.Diagnostics) {
	var settings teamsapppermissionpolicy.Settings
	var diagnostics diag.Diagnostics
	var writtenPaths []path.Path
	for _, field := range []struct {
		name                string
		config, plan, state types.String
		target              *policy.Field[string]
	}{
		{"description", config.Description, plan.Description, state.Description, &settings.Description},
		{"default_catalog_apps_type", config.DefaultCatalogAppsType, plan.DefaultCatalogAppsType, state.DefaultCatalogAppsType, &settings.DefaultCatalogAppsType},
		{"global_catalog_apps_type", config.GlobalCatalogAppsType, plan.GlobalCatalogAppsType, state.GlobalCatalogAppsType, &settings.GlobalCatalogAppsType},
		{"private_catalog_apps_type", config.PrivateCatalogAppsType, plan.PrivateCatalogAppsType, state.PrivateCatalogAppsType, &settings.PrivateCatalogAppsType},
	} {
		if shouldWrite(field.config, field.plan, field.state) {
			convert.FrameworkToGraphString(field.plan, func(value *string) {
				*field.target = policy.Set(*value)
			})
			writtenPaths = append(writtenPaths, path.Root(field.name))
		}
	}
	for _, field := range []struct {
		name                string
		config, plan, state types.Set
		target              *policy.Field[[]*teamsapppermissionpolicy.CatalogApp]
	}{
		{"default_catalog_apps", config.DefaultCatalogApps, plan.DefaultCatalogApps, state.DefaultCatalogApps, &settings.DefaultCatalogApps},
		{"global_catalog_apps", config.GlobalCatalogApps, plan.GlobalCatalogApps, state.GlobalCatalogApps, &settings.GlobalCatalogApps},
		{"private_catalog_apps", config.PrivateCatalogApps, plan.PrivateCatalogApps, state.PrivateCatalogApps, &settings.PrivateCatalogApps},
	} {
		if !shouldWrite(field.config, field.plan, field.state) {
			continue
		}
		attributePath := path.Root(field.name)
		err := convert.FrameworkToGraphObjectsFromStringSet(
			ctx,
			field.plan,
			func(_ context.Context, ids []string) []*teamsapppermissionpolicy.CatalogApp {
				slices.Sort(ids)
				apps := make([]*teamsapppermissionpolicy.CatalogApp, 0, len(ids))
				for _, id := range ids {
					if id == "" {
						diagnostics.AddAttributeError(attributePath, "Invalid app ID", "Each catalog entry must be a nonempty app ID.")
						continue
					}
					apps = append(apps, teamsapppermissionpolicy.NewCatalogApp(id))
				}
				return apps
			},
			func(apps []*teamsapppermissionpolicy.CatalogApp) {
				*field.target = policy.Set(apps)
			},
		)
		if err != nil {
			diagnostics.AddAttributeError(attributePath, "Invalid app IDs", err.Error())
			continue
		}
		writtenPaths = append(writtenPaths, attributePath)
	}
	return settings, writtenPaths, diagnostics
}

func shouldWrite(config, plan, state attr.Value) bool {
	return !config.IsNull() && !plan.IsNull() && !plan.IsUnknown() && !plan.Equal(state)
}
