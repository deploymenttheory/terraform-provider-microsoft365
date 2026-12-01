package graphBetaWindowsUpdatesAutopatchContentApproval

import (
	"context"
	"fmt"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodelswindowsupdates "github.com/microsoftgraph/msgraph-beta-sdk-go/models/windowsupdates"
)

func MapRemoteStateToTerraform(ctx context.Context, data *WindowsUpdatesAutopatchContentApprovalResourceModel, remoteResource graphmodelswindowsupdates.ComplianceChangeable) {
	tflog.Debug(ctx, fmt.Sprintf("Mapping remote state to Terraform state for %s", ResourceName))

	if remoteResource == nil {
		tflog.Debug(ctx, "Remote resource is nil")
		return
	}

	contentApproval, ok := remoteResource.(graphmodelswindowsupdates.ContentApprovalable)
	if !ok {
		tflog.Warn(ctx, "Remote resource is not a ContentApproval type")
		return
	}

	data.ID = convert.GraphToFrameworkString(contentApproval.GetId())
	data.CreatedDateTime = convert.GraphToFrameworkTime(contentApproval.GetCreatedDateTime())
	data.IsRevoked = convert.GraphToFrameworkBool(contentApproval.GetIsRevoked())
	data.RevokedDateTime = convert.GraphToFrameworkTime(contentApproval.GetRevokedDateTime())

	if content := contentApproval.GetContent(); content != nil {
		if catalogContent, ok := content.(graphmodelswindowsupdates.CatalogContentable); ok {
			if catalogEntry := catalogContent.GetCatalogEntry(); catalogEntry != nil {
				data.CatalogEntryId = convert.GraphToFrameworkString(catalogEntry.GetId())

				switch catalogEntry.(type) {
				case graphmodelswindowsupdates.FeatureUpdateCatalogEntryable:
					data.CatalogEntryType = types.StringValue("featureUpdate")
				case graphmodelswindowsupdates.QualityUpdateCatalogEntryable:
					data.CatalogEntryType = types.StringValue("qualityUpdate")
				}
			}
		}
	}

	// Graph returns a deploymentSettings object even when none was set, with every setting null. Only the schedule is
	// modelled, so deployment_settings is mapped only when Graph returns a schedule. A configured empty block stays empty.
	var schedule graphmodelswindowsupdates.ScheduleSettingsable
	if deploymentSettings := contentApproval.GetDeploymentSettings(); deploymentSettings != nil {
		schedule = deploymentSettings.GetSchedule()
	}

	switch {
	case schedule != nil:
		data.DeploymentSettings = &DeploymentSettings{Schedule: &Schedule{StartDateTime: convert.GraphToFrameworkTime(schedule.GetStartDateTime())}}
		if dateDrivenRollout, ok := schedule.GetGradualRollout().(graphmodelswindowsupdates.DateDrivenRolloutSettingsable); ok && dateDrivenRollout != nil {
			data.DeploymentSettings.Schedule.GradualRollout = &GradualRollout{EndDateTime: convert.GraphToFrameworkTime(dateDrivenRollout.GetEndDateTime())}
		}
	case data.DeploymentSettings != nil:
		data.DeploymentSettings.Schedule = nil
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished mapping remote state to Terraform state for %s", ResourceName))
}
