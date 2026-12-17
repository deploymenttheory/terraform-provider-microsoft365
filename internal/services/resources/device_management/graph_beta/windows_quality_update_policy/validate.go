package graphBetaWindowsQualityUpdatePolicy

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ValidateConfig checks rules on approval_settings that span more than one attribute.
// Without it, a duplicate cadence/category pair or a deferral on a manual approval
// is only caught by Graph at apply time, or is dropped by Graph and then shows up
// as an inconsistent result after apply.
func (r *WindowsQualityUpdatePolicyResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var approvalSettings types.Set

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("approval_settings"), &approvalSettings)...)
	if resp.Diagnostics.HasError() || approvalSettings.IsNull() || approvalSettings.IsUnknown() {
		return
	}

	var settings []ApprovalSettingResourceModel
	resp.Diagnostics.Append(approvalSettings.ElementsAs(ctx, &settings, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	seen := make(map[string]bool, len(settings))

	for _, setting := range settings {
		// The schema cannot mark these Required (see approval_settings), so require them here.
		required := []struct {
			name  string
			value types.String
		}{
			{"windows_quality_update_cadence", setting.WindowsQualityUpdateCadence},
			{"windows_quality_update_category", setting.WindowsQualityUpdateCategory},
			{"approval_method_type", setting.ApprovalMethodType},
		}
		for _, attribute := range required {
			if attribute.value.IsNull() {
				resp.Diagnostics.AddAttributeError(
					path.Root("approval_settings"),
					"Missing required approval setting attribute",
					fmt.Sprintf("Every approval_settings entry must set %s.", attribute.name),
				)
			}
		}

		if setting.WindowsQualityUpdateCadence.IsNull() || setting.WindowsQualityUpdateCategory.IsNull() || setting.ApprovalMethodType.IsNull() ||
			setting.WindowsQualityUpdateCadence.IsUnknown() || setting.WindowsQualityUpdateCategory.IsUnknown() ||
			setting.ApprovalMethodType.IsUnknown() || setting.DeferredDeploymentInDay.IsUnknown() {
			continue
		}

		key := approvalSettingKey(setting.WindowsQualityUpdateCadence.ValueString(), setting.WindowsQualityUpdateCategory.ValueString())
		if seen[key] {
			resp.Diagnostics.AddAttributeError(
				path.Root("approval_settings"),
				"Duplicate approval setting",
				fmt.Sprintf("approval_settings has more than one entry for cadence %q and category %q. Each combination may appear at most once.",
					setting.WindowsQualityUpdateCadence.ValueString(), setting.WindowsQualityUpdateCategory.ValueString()),
			)
		}
		seen[key] = true

		switch setting.ApprovalMethodType.ValueString() {
		case "automatic":
			if setting.DeferredDeploymentInDay.IsNull() {
				resp.Diagnostics.AddAttributeError(
					path.Root("approval_settings"),
					"Missing deferral for automatic approval",
					fmt.Sprintf("The approval setting for cadence %q and category %q uses automatic approval, so deferred_deployment_in_day must be set.",
						setting.WindowsQualityUpdateCadence.ValueString(), setting.WindowsQualityUpdateCategory.ValueString()),
				)
			}
		case "manual":
			if !setting.DeferredDeploymentInDay.IsNull() {
				resp.Diagnostics.AddAttributeError(
					path.Root("approval_settings"),
					"Deferral not supported for manual approval",
					fmt.Sprintf("The approval setting for cadence %q and category %q uses manual approval, so deferred_deployment_in_day must not be set.",
						setting.WindowsQualityUpdateCadence.ValueString(), setting.WindowsQualityUpdateCategory.ValueString()),
				)
			}
		}
	}
}

// approvalSettingKey identifies an approval setting: Intune holds at most one per cadence and category.
func approvalSettingKey(cadence, category string) string {
	return cadence + "/" + category
}
