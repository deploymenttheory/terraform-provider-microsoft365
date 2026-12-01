package crud

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

type plannedTimeoutsModel struct {
	ID       types.String   `tfsdk:"id"`
	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

type noTimeoutsModel struct {
	ID types.String `tfsdk:"id"`
}

func timeoutsAttributeSchema(ctx context.Context) schema.Schema {
	return schema.Schema{Attributes: map[string]schema.Attribute{
		"id":       schema.StringAttribute{Computed: true},
		"timeouts": timeouts.Attributes(ctx, timeouts.Opts{Create: true, Read: true, Update: true, Delete: true}),
	}}
}

func timeoutsBlockSchema(ctx context.Context) schema.Schema {
	return schema.Schema{
		Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}},
		Blocks:     map[string]schema.Block{"timeouts": timeouts.Block(ctx, timeouts.Opts{Create: true, Update: true})},
	}
}

// timeoutsValue builds a timeouts object for s with every configured key set to duration, or null when duration is empty.
func timeoutsValue(ctx context.Context, t *testing.T, s schema.Schema, duration string) timeouts.Value {
	t.Helper()
	objectType := s.Type().TerraformType(ctx).(tftypes.Object).AttributeTypes["timeouts"].(tftypes.Object)
	raw := tftypes.NewValue(objectType, nil)
	if duration != "" {
		values := map[string]tftypes.Value{}
		for name := range objectType.AttributeTypes {
			values[name] = tftypes.NewValue(tftypes.String, duration)
		}
		raw = tftypes.NewValue(objectType, values)
	}
	var value timeouts.Value
	state := tfsdk.State{Schema: s, Raw: tftypes.NewValue(s.Type().TerraformType(ctx), map[string]tftypes.Value{
		"id":       tftypes.NewValue(tftypes.String, "1"),
		"timeouts": raw,
	})}
	require.False(t, state.GetAttribute(ctx, path.Root("timeouts"), &value).HasError())
	return value
}

func TestCarryPlannedTimeouts(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name         string
		schema       schema.Schema
		prior, plan  string
		wantDuration string
	}{
		{name: "attribute_added", schema: timeoutsAttributeSchema(ctx), prior: "", plan: "300s", wantDuration: "300s"},
		{name: "attribute_changed", schema: timeoutsAttributeSchema(ctx), prior: "300s", plan: "600s", wantDuration: "600s"},
		{name: "attribute_removed", schema: timeoutsAttributeSchema(ctx), prior: "300s", plan: ""},
		{name: "block_added", schema: timeoutsBlockSchema(ctx), prior: "", plan: "300s", wantDuration: "300s"},
		{name: "block_removed", schema: timeoutsBlockSchema(ctx), prior: "300s", plan: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := tfsdk.Plan{Schema: tc.schema}
			require.False(t, plan.Set(ctx, &plannedTimeoutsModel{ID: types.StringValue("1"), Timeouts: timeoutsValue(ctx, t, tc.schema, tc.plan)}).HasError())
			state := tfsdk.State{Schema: tc.schema}
			require.False(t, state.Set(ctx, &plannedTimeoutsModel{ID: types.StringValue("1"), Timeouts: timeoutsValue(ctx, t, tc.schema, tc.prior)}).HasError())

			diags := CarryPlannedTimeouts(ctx, plan, &state)
			require.False(t, diags.HasError(), diags)

			var got plannedTimeoutsModel
			require.False(t, state.Get(ctx, &got).HasError())
			require.Equal(t, "1", got.ID.ValueString(), "only timeouts may change")
			if tc.wantDuration == "" {
				require.True(t, got.Timeouts.IsNull(), "a removed timeouts block must clear the prior value")
				return
			}
			require.Equal(t, tc.wantDuration, got.Timeouts.Attributes()["create"].(types.String).ValueString())
		})
	}

	t.Run("schema_without_timeouts", func(t *testing.T) {
		s := schema.Schema{Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}}}
		plan := tfsdk.Plan{Schema: s}
		require.False(t, plan.Set(ctx, &noTimeoutsModel{ID: types.StringValue("1")}).HasError())
		state := tfsdk.State{Schema: s}
		require.False(t, state.Set(ctx, &noTimeoutsModel{ID: types.StringValue("1")}).HasError())
		require.False(t, CarryPlannedTimeouts(ctx, plan, &state).HasError())
	})

	t.Run("nil_schema", func(t *testing.T) {
		require.False(t, CarryPlannedTimeouts(ctx, tfsdk.Plan{}, &tfsdk.State{}).HasError())
	})
}
