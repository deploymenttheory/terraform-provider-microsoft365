package graphBetaNetworkSecureEnterpriseBrowser

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NetworkSecureEnterpriseBrowserResourceModel holds the managed configuration.
type NetworkSecureEnterpriseBrowserResourceModel struct {
	ID                    types.String   `tfsdk:"id"`
	InternetAccessEnabled types.Bool     `tfsdk:"internet_access_enabled"`
	PrivateAccessEnabled  types.Bool     `tfsdk:"private_access_enabled"`
	Timeouts              timeouts.Value `tfsdk:"timeouts"`
}

type accessSetting struct {
	IsEnabled *bool `json:"isEnabled"`
}

// browserSettings is the Graph wire format of /networkAccess/secureEnterpriseBrowserConfig.
type browserSettings struct {
	InternetAccess accessSetting `json:"internetAccess"`
	PrivateAccess  accessSetting `json:"privateAccess"`
}
