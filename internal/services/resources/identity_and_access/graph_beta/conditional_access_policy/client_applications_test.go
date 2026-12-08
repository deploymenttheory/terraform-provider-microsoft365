package graphBetaConditionalAccessPolicy

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/microsoft/kiota-abstractions-go/store"
	jsonserialization "github.com/microsoft/kiota-serialization-json-go"
	"github.com/stretchr/testify/require"
)

// Live Graph POST and PATCH return schema error 1007 for either agent list
// set to null. Omission and explicit [] get past that schema validation.
// Serialize through the adapter's backing-store proxy, not a plain writer:
// the plain writer hid the nulls that caused issue #5066.
func TestConstructClientApplications_AgentListsMatchGraphContract(t *testing.T) {
	for _, field := range []struct {
		name string
		set  func(*ConditionalAccessClientApplications, types.Set)
	}{
		{"includeAgentIdServicePrincipals", func(data *ConditionalAccessClientApplications, value types.Set) {
			data.IncludeAgentIdServicePrincipals = value
		}},
		{"excludeAgentIdServicePrincipals", func(data *ConditionalAccessClientApplications, value types.Set) {
			data.ExcludeAgentIdServicePrincipals = value
		}},
	} {
		for _, tc := range []struct {
			name    string
			value   types.Set
			present bool
			want    []string
		}{
			{name: "zero_value", value: types.Set{}},
			{name: "null", value: types.SetNull(types.StringType)},
			{name: "unknown", value: types.SetUnknown(types.StringType)},
			{name: "explicit_empty", value: types.SetValueMust(types.StringType, []attr.Value{}), present: true, want: []string{}},
			{name: "configured_ids", value: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("14ddb4bd-2aee-4603-86d2-467e438cda0a")}), present: true, want: []string{"14ddb4bd-2aee-4603-86d2-467e438cda0a"}},
		} {
			t.Run(field.name+"/"+tc.name, func(t *testing.T) {
				data := clientApplicationsExample()
				field.set(data, tc.value)
				body := clientApplicationsRequest(t, data)
				value, present := body[field.name]
				require.Equal(t, tc.present, present)
				if present {
					list, ok := value.([]any)
					require.True(t, ok, "configured lists must serialize as arrays, never null")
					want := make([]any, len(tc.want))
					for i, item := range tc.want {
						want[i] = item
					}
					require.ElementsMatch(t, want, list)
				}
				require.Equal(t, []any{"ServicePrincipalsInMyTenant"}, body["includeServicePrincipals"])
				require.Equal(t, []any{}, body["excludeServicePrincipals"])
			})
		}
	}
}

func TestConstructClientApplications_WorkloadFilterOmitsUnknownAgentLists(t *testing.T) {
	for _, include := range []struct {
		name  string
		value types.Set
	}{
		{"null", types.SetNull(types.StringType)},
		{"unknown", types.SetUnknown(types.StringType)},
	} {
		for _, exclude := range []struct {
			name  string
			value types.Set
		}{
			{"null", types.SetNull(types.StringType)},
			{"unknown", types.SetUnknown(types.StringType)},
		} {
			for _, mode := range []string{"include", "exclude"} {
				t.Run(include.name+"/"+exclude.name+"/"+mode, func(t *testing.T) {
					data := clientApplicationsExample()
					// These are the explicit empty ordinary principal lists in the
					// ticket. This test asserts mapping, not premium authorization.
					data.IncludeServicePrincipals = types.SetValueMust(types.StringType, []attr.Value{})
					data.IncludeAgentIdServicePrincipals = include.value
					data.ExcludeAgentIdServicePrincipals = exclude.value
					rule := `CustomSecurityAttribute.ServicePrincipals_environment -eq "production"`
					data.ServicePrincipalFilter = &ConditionalAccessFilter{Mode: types.StringValue(mode), Rule: types.StringValue(rule)}
					body := clientApplicationsRequest(t, data)
					require.NotContains(t, body, "includeAgentIdServicePrincipals")
					require.NotContains(t, body, "excludeAgentIdServicePrincipals")
					require.Equal(t, map[string]any{"mode": mode, "rule": rule}, body["servicePrincipalFilter"])
					require.Equal(t, []any{}, body["includeServicePrincipals"])
				})
			}
		}
	}
}

func TestConstructClientApplications_ConfiguredAgentScopeAndFilter(t *testing.T) {
	data := clientApplicationsExample()
	data.IncludeServicePrincipals = types.SetValueMust(types.StringType, []attr.Value{})
	data.IncludeAgentIdServicePrincipals = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("All")})
	data.ExcludeAgentIdServicePrincipals = types.SetValueMust(types.StringType, []attr.Value{})
	data.AgentIdServicePrincipalFilter = &ConditionalAccessFilter{Mode: types.StringValue("exclude"), Rule: types.StringValue(`CustomSecurityAttribute.ServicePrincipals_environment -eq "production"`)}
	body := clientApplicationsRequest(t, data)
	require.Equal(t, []any{"All"}, body["includeAgentIdServicePrincipals"])
	require.Equal(t, []any{}, body["excludeAgentIdServicePrincipals"])
	require.Equal(t, map[string]any{"mode": "exclude", "rule": `CustomSecurityAttribute.ServicePrincipals_environment -eq "production"`}, body["agentIdServicePrincipalFilter"])
	require.NotContains(t, body, "servicePrincipalFilter")
}

func TestConstructClientApplications_InvalidInputs(t *testing.T) {
	numbers := types.SetValueMust(types.Int64Type, []attr.Value{types.Int64Value(1)})
	for _, tc := range []struct {
		name   string
		mutate func(*ConditionalAccessClientApplications)
		want   string
	}{
		{"include_agent_list_type", func(data *ConditionalAccessClientApplications) { data.IncludeAgentIdServicePrincipals = numbers }, "failed to convert include agent id service principals"},
		{"exclude_agent_list_type", func(data *ConditionalAccessClientApplications) { data.ExcludeAgentIdServicePrincipals = numbers }, "failed to convert exclude agent id service principals"},
		{"service_filter_mode", func(data *ConditionalAccessClientApplications) {
			data.ServicePrincipalFilter = &ConditionalAccessFilter{Mode: types.StringValue("invalid")}
		}, "failed to set service principal filter mode"},
		{"agent_filter_mode", func(data *ConditionalAccessClientApplications) {
			data.AgentIdServicePrincipalFilter = &ConditionalAccessFilter{Mode: types.StringValue("invalid")}
		}, "failed to set agent id service principal filter mode"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := clientApplicationsExample()
			tc.mutate(data)
			_, err := constructClientApplications(context.Background(), data)
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func clientApplicationsExample() *ConditionalAccessClientApplications {
	return &ConditionalAccessClientApplications{
		IncludeServicePrincipals:        types.SetValueMust(types.StringType, []attr.Value{types.StringValue("ServicePrincipalsInMyTenant")}),
		ExcludeServicePrincipals:        types.SetValueMust(types.StringType, []attr.Value{}),
		IncludeAgentIdServicePrincipals: types.SetNull(types.StringType),
		ExcludeAgentIdServicePrincipals: types.SetUnknown(types.StringType),
	}
}

func clientApplicationsRequest(t *testing.T, data *ConditionalAccessClientApplications) map[string]any {
	t.Helper()
	body, err := constructClientApplications(context.Background(), data)
	require.NoError(t, err)
	factory := store.NewBackingStoreSerializationWriterProxyFactory(jsonserialization.NewJsonSerializationWriterFactory())
	writer, err := factory.GetSerializationWriter("application/json")
	require.NoError(t, err)
	defer writer.Close()
	require.NoError(t, writer.WriteObjectValue("", body))
	content, err := writer.GetSerializedContent()
	require.NoError(t, err)
	var result map[string]any
	require.NoError(t, json.Unmarshal(content, &result))
	return result
}
