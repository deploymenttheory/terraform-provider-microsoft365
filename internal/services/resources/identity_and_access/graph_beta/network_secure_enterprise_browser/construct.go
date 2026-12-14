package graphBetaNetworkSecureEnterpriseBrowser

import (
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

// constructResource builds the PATCH body from the settings whose planned value is known and differs from state.
// Graph keeps a setting the body omits, so an unconfigured setting is never written.
func constructResource(plan, state NetworkSecureEnterpriseBrowserResourceModel) map[string]any {
	body := map[string]any{}
	for key, values := range map[string][2]types.Bool{
		"internetAccess": {plan.InternetAccessEnabled, state.InternetAccessEnabled},
		"privateAccess":  {plan.PrivateAccessEnabled, state.PrivateAccessEnabled},
	} {
		if values[0].Equal(values[1]) {
			continue
		}
		convert.FrameworkToGraphBool(values[0], func(enabled *bool) {
			body[key] = map[string]any{"isEnabled": *enabled}
		})
	}
	return body
}
