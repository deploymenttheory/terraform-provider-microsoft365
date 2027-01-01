package graphBetaApplicationsOnPremisesDefaultConnectorGroup

import (
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// MapRemoteStateToTerraform maps the connector group returned by Graph to the resource model.
func MapRemoteStateToTerraform(data *OnPremisesDefaultConnectorGroupResourceModel, remoteResource *connectorGroupResponse) {
	data.ID = convert.GraphToFrameworkString(remoteResource.ID)
	data.Name = convert.GraphToFrameworkString(remoteResource.Name)
	data.Region = convert.GraphToFrameworkString(remoteResource.Region)
	data.ConnectorGroupType = convert.GraphToFrameworkString(remoteResource.ConnectorGroupType)
}
