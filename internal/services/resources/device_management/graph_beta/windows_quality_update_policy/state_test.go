package graphBetaWindowsQualityUpdatePolicy_test

import (
	"context"
	"testing"

	graphBetaWindowsQualityUpdatePolicy "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/resources/device_management/graph_beta/windows_quality_update_policy"
	"github.com/hashicorp/terraform-plugin-framework/types"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
)

func remoteApprovalSetting(cadence graphmodels.WindowsQualityUpdateCadence, category graphmodels.WindowsQualityUpdateCategory, method graphmodels.WindowsQualityUpdatePolicyApprovalMethodType, deferral *int32) graphmodels.WindowsQualityUpdateApprovalSettingable {
	setting := graphmodels.NewWindowsQualityUpdateApprovalSetting()
	setting.SetWindowsQualityUpdateCadence(&cadence)
	setting.SetWindowsQualityUpdateCategory(&category)
	setting.SetApprovalMethodType(&method)
	setting.SetDeferredDeploymentInDay(deferral)
	return setting
}

func remoteApprovalSettings() []graphmodels.WindowsQualityUpdateApprovalSettingable {
	one := int32(1)
	return []graphmodels.WindowsQualityUpdateApprovalSettingable{
		remoteApprovalSetting(graphmodels.MONTHLY_WINDOWSQUALITYUPDATECADENCE, graphmodels.SECURITY_WINDOWSQUALITYUPDATECATEGORY, graphmodels.AUTOMATIC_WINDOWSQUALITYUPDATEPOLICYAPPROVALMETHODTYPE, &one),
		remoteApprovalSetting(graphmodels.MONTHLY_WINDOWSQUALITYUPDATECADENCE, graphmodels.NONSECURITY_WINDOWSQUALITYUPDATECATEGORY, graphmodels.MANUAL_WINDOWSQUALITYUPDATEPOLICYAPPROVALMETHODTYPE, nil),
		remoteApprovalSetting(graphmodels.OUTOFBAND_WINDOWSQUALITYUPDATECADENCE, graphmodels.QUICKMACHINERECOVERY_WINDOWSQUALITYUPDATECATEGORY, graphmodels.MANUAL_WINDOWSQUALITYUPDATEPOLICYAPPROVALMETHODTYPE, nil),
	}
}

func approvalSettingsSet(t *testing.T, settings ...graphBetaWindowsQualityUpdatePolicy.ApprovalSettingResourceModel) types.Set {
	t.Helper()
	set, diags := types.SetValueFrom(context.Background(), graphBetaWindowsQualityUpdatePolicy.ApprovalSettingType(), settings)
	if diags.HasError() {
		t.Fatalf("building approval settings set: %v", diags)
	}
	return set
}

func mappedApprovalSettings(t *testing.T, data *graphBetaWindowsQualityUpdatePolicy.WindowsQualityUpdatePolicyResourceModel) []graphBetaWindowsQualityUpdatePolicy.ApprovalSettingResourceModel {
	t.Helper()
	var settings []graphBetaWindowsQualityUpdatePolicy.ApprovalSettingResourceModel
	if diags := data.ApprovalSettings.ElementsAs(context.Background(), &settings, false); diags.HasError() {
		t.Fatalf("reading mapped approval settings: %v", diags)
	}
	return settings
}

// Test 010: approval settings are mapped from Graph, keeping only the combinations already in state
func TestUnitResourceWindowsQualityUpdatePolicy_10_MapApprovalSettings(t *testing.T) {
	ctx := context.Background()

	t.Run("no prior value records every remote entry", func(t *testing.T) {
		data := &graphBetaWindowsQualityUpdatePolicy.WindowsQualityUpdatePolicyResourceModel{
			ApprovalSettings: types.SetUnknown(graphBetaWindowsQualityUpdatePolicy.ApprovalSettingType()),
		}

		graphBetaWindowsQualityUpdatePolicy.MapApprovalSettingsToTerraform(ctx, data, remoteApprovalSettings())

		if got := len(mappedApprovalSettings(t, data)); got != 3 {
			t.Fatalf("expected 3 approval settings, got %d", got)
		}
	})

	t.Run("prior value limits state to its combinations", func(t *testing.T) {
		data := &graphBetaWindowsQualityUpdatePolicy.WindowsQualityUpdatePolicyResourceModel{
			ApprovalSettings: approvalSettingsSet(t, graphBetaWindowsQualityUpdatePolicy.ApprovalSettingResourceModel{
				WindowsQualityUpdateCadence:  types.StringValue("monthly"),
				WindowsQualityUpdateCategory: types.StringValue("security"),
				ApprovalMethodType:           types.StringValue("automatic"),
				DeferredDeploymentInDay:      types.Int32Value(5),
			}),
		}

		graphBetaWindowsQualityUpdatePolicy.MapApprovalSettingsToTerraform(ctx, data, remoteApprovalSettings())

		settings := mappedApprovalSettings(t, data)
		if len(settings) != 1 {
			t.Fatalf("expected 1 approval setting, got %d", len(settings))
		}
		// The remote value wins over the prior one, so drift on a managed combination still shows up.
		if got := settings[0].DeferredDeploymentInDay.ValueInt32(); got != 1 {
			t.Fatalf("expected remote deferral 1, got %d", got)
		}
	})

	t.Run("no remote entries maps to null", func(t *testing.T) {
		data := &graphBetaWindowsQualityUpdatePolicy.WindowsQualityUpdatePolicyResourceModel{
			ApprovalSettings: types.SetNull(graphBetaWindowsQualityUpdatePolicy.ApprovalSettingType()),
		}

		graphBetaWindowsQualityUpdatePolicy.MapApprovalSettingsToTerraform(ctx, data, nil)

		if !data.ApprovalSettings.IsNull() {
			t.Fatalf("expected null approval settings, got %s", data.ApprovalSettings)
		}
	})
}
