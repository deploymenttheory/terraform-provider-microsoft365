// REF: https://learn.microsoft.com/en-us/graph/api/resources/connectorgroup?view=graph-rest-beta
package graphBetaApplicationsOnPremisesDefaultConnectorGroup

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OnPremisesDefaultConnectorGroupResourceModel represents the tenant default connector group.
type OnPremisesDefaultConnectorGroupResourceModel struct {
	ID                 types.String   `tfsdk:"id"`
	Name               types.String   `tfsdk:"name"`
	Region             types.String   `tfsdk:"region"`
	ConnectorGroupType types.String   `tfsdk:"connector_group_type"`
	Timeouts           timeouts.Value `tfsdk:"timeouts"`
}

// connectorGroupRequest is the PATCH body. Only the writable name and region are sent.
type connectorGroupRequest struct {
	Name   *string `json:"name,omitempty"`
	Region *string `json:"region,omitempty"`
}

// connectorGroupResponse is the connectorGroup Graph returns, with region and connectorGroupType as strings so values
// missing from the SDK enums (such as region "japan") are kept.
type connectorGroupResponse struct {
	ID                 *string `json:"id"`
	Name               *string `json:"name"`
	ConnectorGroupType *string `json:"connectorGroupType"`
	IsDefault          *bool   `json:"isDefault"`
	Region             *string `json:"region"`
}

type connectorGroupCollectionResponse struct {
	Value []connectorGroupResponse `json:"value"`
}
