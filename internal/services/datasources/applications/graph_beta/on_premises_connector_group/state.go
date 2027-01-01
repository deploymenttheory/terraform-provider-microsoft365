package graphBetaApplicationsOnPremisesConnectorGroup

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToDataSource maps the connector group to the data source model. id and name are always taken from Graph,
// so a lookup with different letter case returns the canonical values that other resources compare against.
func MapRemoteStateToDataSource(ctx context.Context, data *OnPremisesConnectorGroupDataSourceModel, remoteResource *connectorGroupResponse) {
	data.ID = convert.GraphToFrameworkString(remoteResource.ID)
	data.Name = convert.GraphToFrameworkString(remoteResource.Name)
	data.IsDefault = convert.GraphToFrameworkBool(remoteResource.IsDefault)
	data.Region = convert.GraphToFrameworkString(remoteResource.Region)
	data.ConnectorGroupType = convert.GraphToFrameworkString(remoteResource.ConnectorGroupType)

	tflog.Debug(ctx, fmt.Sprintf("Finished mapping data source %s with id %s", DataSourceName, data.ID.ValueString()))
}
