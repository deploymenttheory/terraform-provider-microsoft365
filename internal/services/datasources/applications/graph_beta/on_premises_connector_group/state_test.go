package graphBetaApplicationsOnPremisesConnectorGroup

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestMapRemoteStateToDataSourceUsesGraphValues(t *testing.T) {
	remoteID, remoteName, region := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "Default", "japan"
	isDefault := true
	data := &OnPremisesConnectorGroupDataSourceModel{
		ID:   types.StringValue("AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE"),
		Name: types.StringValue("DEFAULT"),
	}

	MapRemoteStateToDataSource(context.Background(), data, &connectorGroupResponse{ID: &remoteID, Name: &remoteName, IsDefault: &isDefault, Region: &region})

	if data.ID.ValueString() != remoteID || data.Name.ValueString() != remoteName {
		t.Fatalf("id, name = %q, %q, want Graph values %q, %q", data.ID.ValueString(), data.Name.ValueString(), remoteID, remoteName)
	}
	if !data.IsDefault.ValueBool() || data.Region.ValueString() != region {
		t.Fatalf("is_default, region = %v, %q", data.IsDefault.ValueBool(), data.Region.ValueString())
	}
}
