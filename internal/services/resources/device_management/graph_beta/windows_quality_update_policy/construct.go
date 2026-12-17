package graphBetaWindowsQualityUpdatePolicy

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
)

// Main entry point to construct the intune windows quality update profile resource for the Terraform provider.
func constructResource(ctx context.Context, data *WindowsQualityUpdatePolicyResourceModel) (graphmodels.WindowsQualityUpdatePolicyable, error) {
	tflog.Debug(ctx, fmt.Sprintf("Constructing %s resource from model", ResourceName))

	requestBody := graphmodels.NewWindowsQualityUpdatePolicy()

	convert.FrameworkToGraphString(data.DisplayName, requestBody.SetDisplayName)
	convert.FrameworkToGraphString(data.Description, requestBody.SetDescription)
	convert.FrameworkToGraphBool(data.HotpatchEnabled, requestBody.SetHotpatchEnabled)

	if err := convert.FrameworkToGraphStringSet(ctx, data.RoleScopeTagIds, requestBody.SetRoleScopeTagIds); err != nil {
		return nil, fmt.Errorf("failed to set role scope tags: %s", err)
	}

	if err := constructApprovalSettings(ctx, data, requestBody); err != nil {
		return nil, fmt.Errorf("failed to set approval settings: %s", err)
	}

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{
			"error": err.Error(),
		})
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished constructing %s resource", ResourceName))

	return requestBody, nil
}

// constructApprovalSettings sets approvalSettings only when the plan holds a value, so that
// omitting the attribute leaves Intune to fill in its defaults.
func constructApprovalSettings(ctx context.Context, data *WindowsQualityUpdatePolicyResourceModel, requestBody graphmodels.WindowsQualityUpdatePolicyable) error {
	if data.ApprovalSettings.IsNull() || data.ApprovalSettings.IsUnknown() {
		return nil
	}

	var settings []ApprovalSettingResourceModel
	if diags := data.ApprovalSettings.ElementsAs(ctx, &settings, false); diags.HasError() {
		return fmt.Errorf("%v", diags.Errors())
	}

	approvalSettings := make([]graphmodels.WindowsQualityUpdateApprovalSettingable, 0, len(settings))

	for _, setting := range settings {
		approvalSetting := graphmodels.NewWindowsQualityUpdateApprovalSetting()

		if err := convert.FrameworkToGraphEnum(setting.WindowsQualityUpdateCadence, graphmodels.ParseWindowsQualityUpdateCadence, approvalSetting.SetWindowsQualityUpdateCadence); err != nil {
			return fmt.Errorf("invalid windows_quality_update_cadence: %s", err)
		}
		if err := convert.FrameworkToGraphEnum(setting.WindowsQualityUpdateCategory, graphmodels.ParseWindowsQualityUpdateCategory, approvalSetting.SetWindowsQualityUpdateCategory); err != nil {
			return fmt.Errorf("invalid windows_quality_update_category: %s", err)
		}
		if err := convert.FrameworkToGraphEnum(setting.ApprovalMethodType, graphmodels.ParseWindowsQualityUpdatePolicyApprovalMethodType, approvalSetting.SetApprovalMethodType); err != nil {
			return fmt.Errorf("invalid approval_method_type: %s", err)
		}
		convert.FrameworkToGraphInt32(setting.DeferredDeploymentInDay, approvalSetting.SetDeferredDeploymentInDay)

		approvalSettings = append(approvalSettings, approvalSetting)
	}

	requestBody.SetApprovalSettings(approvalSettings)

	return nil
}
