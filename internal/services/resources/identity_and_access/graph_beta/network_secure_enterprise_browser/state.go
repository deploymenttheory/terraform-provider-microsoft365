package graphBetaNetworkSecureEnterpriseBrowser

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// MapRemoteStateToTerraform maps the Graph settings to state. It returns errInvalidBrowserResponse, leaving state
// unchanged, when Graph omits either setting.
func MapRemoteStateToTerraform(state *NetworkSecureEnterpriseBrowserResourceModel, remote *browserResponse) error {
	if remote == nil || remote.InternetAccess == nil || remote.InternetAccess.IsEnabled == nil ||
		remote.PrivateAccess == nil || remote.PrivateAccess.IsEnabled == nil {
		return errInvalidBrowserResponse
	}
	state.ID = types.StringValue(singletonID)
	state.InternetAccess = &AccessResourceModel{IsEnabled: types.BoolValue(*remote.InternetAccess.IsEnabled)}
	state.PrivateAccess = &AccessResourceModel{IsEnabled: types.BoolValue(*remote.PrivateAccess.IsEnabled)}
	return nil
}
