// REF: https://learn.microsoft.com/en-us/graph/api/resources/connectorgroup?view=graph-rest-beta
package graphBetaApplicationsOnPremisesConnectorGroup

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/datasource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OnPremisesConnectorGroupDataSourceModel represents an Application Proxy connector group.
type OnPremisesConnectorGroupDataSourceModel struct {
	ID                 types.String   `tfsdk:"id"`
	Name               types.String   `tfsdk:"name"`
	IsDefault          types.Bool     `tfsdk:"is_default"`
	Region             types.String   `tfsdk:"region"`
	ConnectorGroupType types.String   `tfsdk:"connector_group_type"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
}

// connectorGroupResponse is the connectorGroup Graph returns. region and connectorGroupType are decoded as strings,
// not the SDK enums, so values the SDK does not know (such as region "japan") are kept.
type connectorGroupResponse struct {
	ID                 *string `json:"id"`
	Name               *string `json:"name"`
	ConnectorGroupType *string `json:"connectorGroupType"`
	IsDefault          *bool   `json:"isDefault"`
	Region             *string `json:"region"`
}

// connectorGroupCollectionResponse is the connectorGroups collection Graph returns.
type connectorGroupCollectionResponse struct {
	Value []connectorGroupResponse `json:"value"`
}
