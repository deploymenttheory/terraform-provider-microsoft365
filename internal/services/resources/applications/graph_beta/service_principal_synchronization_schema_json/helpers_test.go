package graphBetaServicePrincipalSynchronizationSchemaJson

import (
	"fmt"
	"testing"
)

func TestSchemaJSONSemanticallyEqual(t *testing.T) {
	const defaults = `[{"key":"defaultSourceObjectMappings","value":"[{\"OriginalJoiningProperty\":\"%s\",\"TargetObjectName\":\"%s\"}]"}]`

	tests := []struct {
		name  string
		prior string
		got   string
		want  bool
	}{
		{
			name:  "formatting and property order",
			prior: `[{"name":"a","enabled":true}]`,
			got:   "[ {\"enabled\": true,\n \"name\": \"a\"} ]",
			want:  true,
		},
		{
			name:  "version and OData annotations",
			prior: `[{"name":"a","version":"1"}]`,
			got:   `[{"@odata.type":"#x","name":"a","version":"2"}]`,
			want:  true,
		},
		{
			name:  "required in both directions",
			prior: `[{"name":"a","required":false},{"name":"b","required":true}]`,
			got:   `[{"name":"a","required":true},{"name":"b","required":false}]`,
			want:  true,
		},
		{
			name:  "other attribute property",
			prior: `[{"name":"a","required":false,"caseExact":false}]`,
			got:   `[{"name":"a","required":true,"caseExact":true}]`,
			want:  false,
		},
		{
			name:  "managed metadata values",
			prior: `[{"metadata":[{"key":"OriginalJoiningProperty","value":"userName"},{"key":"Unsynchronized","value":"false"}]}]`,
			got:   `[{"metadata":[{"key":"OriginalJoiningProperty","value":"externalId"},{"key":"Unsynchronized","value":"true"}]}]`,
			want:  true,
		},
		{
			name:  "managed metadata entry with an OData annotation",
			prior: `[{"metadata":[{"key":"OriginalJoiningProperty","value":"userName"}]}]`,
			got:   `[{"metadata":[{"@odata.type":"#x","key":"OriginalJoiningProperty","value":"externalId"}]}]`,
			want:  true,
		},
		{
			name:  "other metadata value",
			prior: `[{"metadata":[{"key":"IsCustomerDefined","value":"false"}]}]`,
			got:   `[{"metadata":[{"key":"IsCustomerDefined","value":"true"}]}]`,
			want:  false,
		},
		{
			name:  "managed metadata hides no other change",
			prior: `[{"name":"a","metadata":[{"key":"OriginalJoiningProperty","value":"userName"}]}]`,
			got:   `[{"name":"b","metadata":[{"key":"OriginalJoiningProperty","value":"externalId"}]}]`,
			want:  false,
		},
		{
			name:  "OriginalJoiningProperty in defaultSourceObjectMappings",
			prior: fmt.Sprintf(defaults, "mailNickname", "User"),
			got:   fmt.Sprintf(defaults, "objectId", "User"),
			want:  true,
		},
		{
			name:  "other property in defaultSourceObjectMappings",
			prior: fmt.Sprintf(defaults, "mailNickname", "User"),
			got:   fmt.Sprintf(defaults, "mailNickname", "Group"),
			want:  false,
		},
		{
			name:  "array of strings",
			prior: `[{"supportedApis":["a","b"]}]`,
			got:   `[{"supportedApis":["a","c"]}]`,
			want:  false,
		},
		{
			name:  "defaultSourceObjectMappings value that is not a string",
			prior: `[{"key":"defaultSourceObjectMappings","value":null}]`,
			got:   `[{"key":"defaultSourceObjectMappings","value":null}]`,
			want:  true,
		},
		{
			name:  "defaultSourceObjectMappings value that is not JSON",
			prior: `[{"key":"defaultSourceObjectMappings","value":"a"}]`,
			got:   `[{"key":"defaultSourceObjectMappings","value":"b"}]`,
			want:  false,
		},
		{
			name:  "defaultSourceObjectMappings value that is not a JSON array",
			prior: `[{"key":"defaultSourceObjectMappings","value":"{\"OriginalJoiningProperty\":\"a\"}"}]`,
			got:   `[{"key":"defaultSourceObjectMappings","value":"{\"OriginalJoiningProperty\":\"b\"}"}]`,
			want:  false,
		},
		{
			name:  "invalid JSON",
			prior: `[`,
			got:   `[`,
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := schemaJSONSemanticallyEqual(tt.prior, tt.got); got != tt.want {
				t.Errorf("schemaJSONSemanticallyEqual() = %v, want %v", got, tt.want)
			}
		})
	}
}
