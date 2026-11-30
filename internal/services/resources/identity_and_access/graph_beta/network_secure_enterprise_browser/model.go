package graphBetaNetworkSecureEnterpriseBrowser

import (
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NetworkSecureEnterpriseBrowserResourceModel holds the managed configuration.
type NetworkSecureEnterpriseBrowserResourceModel struct {
	ID             types.String         `tfsdk:"id"`
	InternetAccess *AccessResourceModel `tfsdk:"internet_access"`
	PrivateAccess  *AccessResourceModel `tfsdk:"private_access"`
	Timeouts       timeouts.Value       `tfsdk:"timeouts"`
}

// AccessResourceModel follows the internetAccess and privateAccess API objects.
type AccessResourceModel struct {
	IsEnabled types.Bool `tfsdk:"is_enabled"`
}

type accessResponse struct {
	IsEnabled *bool `json:"isEnabled"`
}

type browserResponse struct {
	InternetAccess *accessResponse `json:"internetAccess"`
	PrivateAccess  *accessResponse `json:"privateAccess"`
}
