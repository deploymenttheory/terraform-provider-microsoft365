package graphBetaWinGetApp

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	serialization "github.com/microsoft/kiota-serialization-json-go"
	"github.com/stretchr/testify/require"
)

func winGetAppTestModel() WinGetAppResourceModel {
	return WinGetAppResourceModel{
		PackageIdentifier:             types.StringValue("9NBLGGH4NNS1"),
		AutomaticallyGenerateMetadata: types.BoolValue(false),
		DisplayName:                   types.StringValue("App Installer"),
		Description:                   types.StringValue("Description"),
		Publisher:                     types.StringValue("Microsoft Corporation"),
		IsFeatured:                    types.BoolValue(false),
		PrivacyInformationUrl:         types.StringNull(),
		InformationUrl:                types.StringNull(),
		Owner:                         types.StringNull(),
		Developer:                     types.StringNull(),
		Notes:                         types.StringValue("updated notes"),
		ManifestHash:                  types.StringNull(),
		RoleScopeTagIds:               types.SetValueMust(types.StringType, []attr.Value{types.StringValue("0")}),
		LargeIcon: types.ObjectNull(map[string]attr.Type{
			"type":  types.StringType,
			"value": types.StringType,
		}),
	}
}

func constructWinGetAppPayload(t *testing.T, isUpdate bool) map[string]any {
	t.Helper()
	model := winGetAppTestModel()
	body, err := constructResource(context.Background(), &model, isUpdate)
	require.NoError(t, err)

	writer := serialization.NewJsonSerializationWriter()
	require.NoError(t, writer.WriteObjectValue("", body))
	data, err := writer.GetSerializedContent()
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal(data, &payload))
	return payload
}

func TestUnitWinGetAppConstructCreateSendsRepositoryType(t *testing.T) {
	payload := constructWinGetAppPayload(t, false)
	require.Equal(t, "microsoftStore", payload["repositoryType"])
	require.Equal(t, "9NBLGGH4NNS1", payload["packageIdentifier"])
}

// Graph rejects a PATCH that carries repositoryType with
// "The property 'RepositoryType' cannot be patched.", so updates must leave it out.
func TestUnitWinGetAppConstructUpdateOmitsRepositoryType(t *testing.T) {
	payload := constructWinGetAppPayload(t, true)
	require.NotContains(t, payload, "repositoryType")
	require.NotContains(t, payload, "packageIdentifier")
	require.Equal(t, "updated notes", payload["notes"])
}
