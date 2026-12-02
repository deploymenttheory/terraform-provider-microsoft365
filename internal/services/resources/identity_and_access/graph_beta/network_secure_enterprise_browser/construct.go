package graphBetaNetworkSecureEnterpriseBrowser

import (
	"errors"
)

var errUnknownBrowserSettings = errors.New("internet_access.is_enabled and private_access.is_enabled must be known and non-null")

// constructResource builds the PATCH body. With a nil state it sends both settings; otherwise only the changed ones,
// and an empty map when nothing changed.
func constructResource(plan NetworkSecureEnterpriseBrowserResourceModel, state *NetworkSecureEnterpriseBrowserResourceModel) (map[string]any, error) {
	body := map[string]any{}
	for _, item := range []struct {
		key      string
		planned  *AccessResourceModel
		previous func(*NetworkSecureEnterpriseBrowserResourceModel) *AccessResourceModel
	}{
		{"internetAccess", plan.InternetAccess, func(m *NetworkSecureEnterpriseBrowserResourceModel) *AccessResourceModel { return m.InternetAccess }},
		{"privateAccess", plan.PrivateAccess, func(m *NetworkSecureEnterpriseBrowserResourceModel) *AccessResourceModel { return m.PrivateAccess }},
	} {
		if item.planned == nil || item.planned.IsEnabled.IsNull() || item.planned.IsEnabled.IsUnknown() {
			return nil, errUnknownBrowserSettings
		}
		if state != nil {
			if prev := item.previous(state); prev != nil && prev.IsEnabled.Equal(item.planned.IsEnabled) {
				continue
			}
		}
		body[item.key] = map[string]any{"isEnabled": item.planned.IsEnabled.ValueBool()}
	}
	return body, nil
}
