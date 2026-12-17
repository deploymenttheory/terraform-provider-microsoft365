package graphBetaWindowsQualityUpdatePolicy

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// WindowsQualityUpdatePolicyResourceModel defines the primary resource
type WindowsQualityUpdatePolicyResourceModel struct {
	ID                   types.String   `tfsdk:"id"`
	DisplayName          types.String   `tfsdk:"display_name"`
	Description          types.String   `tfsdk:"description"`
	CreatedDateTime      types.String   `tfsdk:"created_date_time"`
	LastModifiedDateTime types.String   `tfsdk:"last_modified_date_time"`
	RoleScopeTagIds      types.Set      `tfsdk:"role_scope_tag_ids"`
	HotpatchEnabled      types.Bool     `tfsdk:"hotpatch_enabled"`
	ApprovalSettings     types.Set      `tfsdk:"approval_settings"`
	Assignments          types.Set      `tfsdk:"assignments"`
	Timeouts             timeouts.Value `tfsdk:"timeouts"`
}

// ApprovalSettingResourceModel is one entry of approval_settings: how updates of one cadence and category are approved.
type ApprovalSettingResourceModel struct {
	WindowsQualityUpdateCadence  types.String `tfsdk:"windows_quality_update_cadence"`
	WindowsQualityUpdateCategory types.String `tfsdk:"windows_quality_update_category"`
	ApprovalMethodType           types.String `tfsdk:"approval_method_type"`
	DeferredDeploymentInDay      types.Int32  `tfsdk:"deferred_deployment_in_day"`
}
