package teamsAdminAPIMicrosoftTeamsTeamsAppPermissionPolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type TeamsAppPermissionPolicyResourceModel struct {
	ID                     types.String   `tfsdk:"id"`
	Name                   types.String   `tfsdk:"name"`
	Description            types.String   `tfsdk:"description"`
	DefaultCatalogAppsType types.String   `tfsdk:"default_catalog_apps_type"`
	GlobalCatalogAppsType  types.String   `tfsdk:"global_catalog_apps_type"`
	PrivateCatalogAppsType types.String   `tfsdk:"private_catalog_apps_type"`
	DefaultCatalogApps     types.Set      `tfsdk:"default_catalog_apps"`
	GlobalCatalogApps      types.Set      `tfsdk:"global_catalog_apps"`
	PrivateCatalogApps     types.Set      `tfsdk:"private_catalog_apps"`
	Timeouts               timeouts.Value `tfsdk:"timeouts"`
}
