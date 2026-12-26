package graphBetaWindowsQualityUpdatePolicy

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// ModifyPlan handles plan modification for diff suppression
func (r *WindowsQualityUpdatePolicyResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	tflog.Debug(ctx, "Modify Plan Place holder")
}

// nullWhenNotConfiguredInt32 plans an unset deferred_deployment_in_day as null instead of unknown.
// The attribute is only Computed to satisfy Terraform core (see approval_settings in the schema);
// Graph returns null for it on manual approvals, so an unknown value would only churn the set
// elements of manual entries in every plan that changes anything else.
//
// It acts only on an unknown plan value: when approval_settings is omitted altogether the config
// value is null too, but the plan then carries the prior state, which must be kept as it is.
type nullWhenNotConfiguredInt32 struct{}

func (nullWhenNotConfiguredInt32) Description(_ context.Context) string {
	return "Plans the value as null when it is not set in configuration."
}

func (m nullWhenNotConfiguredInt32) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

func (nullWhenNotConfiguredInt32) PlanModifyInt32(_ context.Context, req planmodifier.Int32Request, resp *planmodifier.Int32Response) {
	if req.ConfigValue.IsNull() && req.PlanValue.IsUnknown() {
		resp.PlanValue = types.Int32Null()
	}
}
