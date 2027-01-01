package graphBetaApplicationsOnPremisesConnectorGroup

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToDataSource maps the connector group to the data source model. A configured id or name is kept as
// written, because Terraform rejects a data source result that changes a configured value, including its letter case.
func MapRemoteStateToDataSource(ctx context.Context, data *OnPremisesConnectorGroupDataSourceModel, remoteResource *connectorGroupResponse) {
	if data.ID.IsNull() {
		data.ID = convert.GraphToFrameworkString(remoteResource.ID)
	}
	if data.Name.IsNull() {
		data.Name = convert.GraphToFrameworkString(remoteResource.Name)
	}
	data.IsDefault = convert.GraphToFrameworkBool(remoteResource.IsDefault)
	data.Region = convert.GraphToFrameworkString(remoteResource.Region)
	data.ConnectorGroupType = convert.GraphToFrameworkString(remoteResource.ConnectorGroupType)

	tflog.Debug(ctx, fmt.Sprintf("Finished mapping data source %s with id %s", DataSourceName, data.ID.ValueString()))
}
