package crud

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

// CarryPlannedTimeouts copies the planned timeouts into an Update response state.
//
// The framework seeds an Update response with the prior state, and Read keeps the timeouts it is given because Graph
// has no such field. An Update that builds its read-back request from that state therefore returns the prior timeouts,
// and Terraform rejects the result ("Provider produced inconsistent result after apply: .timeouts") whenever the
// configuration adds, changes or removes a timeouts block, or the state came from an import, which never sets
// timeouts (issue #4849). Call it after the write and before building the read-back request from resp.State.
//
// A schema without a timeouts attribute or block is left unchanged.
func CarryPlannedTimeouts(ctx context.Context, plan tfsdk.Plan, state *tfsdk.State) diag.Diagnostics {
	if !hasTimeouts(plan) {
		return nil
	}
	var timeouts attr.Value
	diags := plan.GetAttribute(ctx, path.Root("timeouts"), &timeouts)
	if diags.HasError() {
		return diags
	}
	return append(diags, state.SetAttribute(ctx, path.Root("timeouts"), timeouts)...)
}

// hasTimeouts reports whether the plan's schema defines timeouts, as an attribute or as a block.
func hasTimeouts(plan tfsdk.Plan) bool {
	if plan.Schema == nil {
		return false
	}
	if _, ok := plan.Schema.GetAttributes()["timeouts"]; ok {
		return true
	}
	_, ok := plan.Schema.GetBlocks()["timeouts"]
	return ok
}
