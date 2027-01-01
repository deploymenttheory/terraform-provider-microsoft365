package graphBetaApplicationsOnPremisesDefaultConnectorGroup

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// constructResource builds the PATCH body from the configured values that differ from current. Region is sent only
// when it changes, because Graph rejects any region write while connectors or applications are assigned.
func constructResource(plan, current *OnPremisesDefaultConnectorGroupResourceModel) (connectorGroupRequest, bool) {
	var body connectorGroupRequest
	if changed(plan.Name, current.Name) {
		body.Name = plan.Name.ValueStringPointer()
	}
	if changed(plan.Region, current.Region) {
		body.Region = plan.Region.ValueStringPointer()
	}
	return body, body.Name != nil || body.Region != nil
}

func changed(planned, current types.String) bool {
	return !planned.IsNull() && !planned.IsUnknown() && planned.ValueString() != current.ValueString()
}
