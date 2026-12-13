package graphBetaWinGetApp

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/stretchr/testify/require"
)

func winGetAppSchema(t *testing.T) schema.Schema {
	t.Helper()
	resp := &resource.SchemaResponse{}
	NewWinGetAppResource().Schema(context.Background(), resource.SchemaRequest{}, resp)
	require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
	return resp.Schema
}

// last_modified_date_time changes on every update, so it must not keep its prior value in the plan.
func TestUnitWinGetAppSchemaLastModifiedHasNoPlanModifier(t *testing.T) {
	attr, ok := winGetAppSchema(t).Attributes["last_modified_date_time"].(schema.StringAttribute)
	require.True(t, ok)
	require.Empty(t, attr.PlanModifiers)
}

// Optional+Computed attributes left out of config keep their state value instead of planning as unknown.
func TestUnitWinGetAppSchemaKeepsOmittedComputedValues(t *testing.T) {
	s := winGetAppSchema(t)
	for _, name := range []string{"display_name", "description", "publisher"} {
		attr, ok := s.Attributes[name].(schema.StringAttribute)
		require.True(t, ok, name)
		require.NotEmpty(t, attr.PlanModifiers, name)
	}

	isFeatured, ok := s.Attributes["is_featured"].(schema.BoolAttribute)
	require.True(t, ok)
	require.Len(t, isFeatured.PlanModifiers, 2)
}
