package graphBetaNetworkForwardingOptions

import (
	stderrors "errors"
	"fmt"

	models "github.com/microsoftgraph/msgraph-beta-sdk-go/models/networkaccess"
)

var (
	errMissingDNSState = stderrors.New("skip_dns_lookup_state must be explicitly configured")
	errInvalidDNSState = stderrors.New("skip_dns_lookup_state must be enabled or disabled")
)

// constructResource builds the PATCH body, which carries only skipDnsLookupState.
func constructResource(plan NetworkForwardingOptionsResourceModel) (models.ForwardingOptionsable, error) {
	if plan.SkipDNSLookupState.IsNull() || plan.SkipDNSLookupState.IsUnknown() {
		return nil, errMissingDNSState
	}
	value := plan.SkipDNSLookupState.ValueString()
	if value != "enabled" && value != "disabled" {
		return nil, errInvalidDNSState
	}
	parsed, err := models.ParseStatus(value)
	if err != nil {
		return nil, fmt.Errorf("parse DNS forwarding status: %w", err)
	}
	// A fresh model prevents Graph additional properties from being echoed back into shared settings.
	body := models.NewForwardingOptions()
	body.SetSkipDnsLookupState(parsed.(*models.Status))
	return body, nil
}
