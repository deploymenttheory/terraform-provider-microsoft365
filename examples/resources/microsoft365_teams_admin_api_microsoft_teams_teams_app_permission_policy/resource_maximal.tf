variable "microsoft_app_ids" {
  description = "Teams app IDs from the Microsoft catalog to include in this policy."
  type        = set(string)
}

variable "third_party_app_ids" {
  description = "Teams app IDs from the third-party catalog to include in this policy."
  type        = set(string)
}

variable "organization_app_ids" {
  description = "Teams app IDs from the organization catalog to include in this policy."
  type        = set(string)
}

resource "microsoft365_teams_admin_api_microsoft_teams_teams_app_permission_policy" "maximal" {
  name        = "terraform-app-permission-maximal"
  description = "Custom Teams app permission policy with settings for all three catalogs"

  default_catalog_apps_type = "AllowedAppList"
  default_catalog_apps      = var.microsoft_app_ids

  global_catalog_apps_type = "BlockedAppList"
  global_catalog_apps      = var.third_party_app_ids

  private_catalog_apps_type = "AllowedAppList"
  private_catalog_apps      = var.organization_app_ids

  timeouts = {
    create = "5m"
    read   = "2m"
    update = "5m"
    delete = "5m"
  }
}
