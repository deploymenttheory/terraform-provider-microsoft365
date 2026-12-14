package graphBetaNetworkSecureEnterpriseBrowser

import (
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
)

var errInvalidBrowserResponse = errors.New("graph omitted internetAccess.isEnabled or privateAccess.isEnabled; existing state is retained")

// MapRemoteStateToTerraform maps the Graph settings to state. It leaves state unchanged and returns an error when
// Graph omits either setting.
func MapRemoteStateToTerraform(state *NetworkSecureEnterpriseBrowserResourceModel, remote browserSettings) error {
	internet := convert.GraphToFrameworkBool(remote.InternetAccess.IsEnabled)
	private := convert.GraphToFrameworkBool(remote.PrivateAccess.IsEnabled)
	if internet.IsNull() || private.IsNull() {
		return errInvalidBrowserResponse
	}
	state.ID = types.StringValue(singletonID)
	state.InternetAccessEnabled = internet
	state.PrivateAccessEnabled = private
	return nil
}
