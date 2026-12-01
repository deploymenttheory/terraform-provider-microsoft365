package graphBetaApplicationsOnPremisesPublishing

import "github.com/hashicorp/terraform-plugin-framework/types"

// constructOnPremisesPublishingPatchPayload builds the PATCH body. With a prior state it sends only changed values:
// Graph rejects web-app-only properties on a nonwebapp PATCH (NonwebApp_InvalidPropertyPatch), even unchanged ones.
func constructOnPremisesPublishingPatchPayload(plan OnPremisesPublishingResourceModel, prior *OnPremisesPublishingResourceModel) map[string]any {
	onPremisesPublishing := map[string]any{}
	var p OnPremisesPublishingResourceModel
	if prior != nil {
		p = *prior
	}
	addString := func(key string, planned, previous types.String) {
		if planned.IsNull() || planned.IsUnknown() || (prior != nil && planned.Equal(previous)) {
			return
		}
		onPremisesPublishing[key] = planned.ValueString()
	}
	addBool := func(key string, planned, previous types.Bool) {
		if planned.IsNull() || planned.IsUnknown() || (prior != nil && planned.Equal(previous)) {
			return
		}
		onPremisesPublishing[key] = planned.ValueBool()
	}

	addString("alternateUrl", plan.AlternateUrl, p.AlternateUrl)
	addString("applicationServerTimeout", plan.ApplicationServerTimeout, p.ApplicationServerTimeout)
	addString("applicationType", plan.ApplicationType, p.ApplicationType)
	addString("externalAuthenticationType", plan.ExternalAuthenticationType, p.ExternalAuthenticationType)
	addString("internalUrl", plan.InternalUrl, p.InternalUrl)
	addString("externalUrl", plan.ExternalUrl, p.ExternalUrl)
	addString("trafficRoutingMethod", plan.TrafficRoutingMethod, p.TrafficRoutingMethod)
	addString("wafProvider", plan.WafProvider, p.WafProvider)

	addBool("isAccessibleViaZTNAClient", plan.IsAccessibleViaZTNAClient, p.IsAccessibleViaZTNAClient)
	addBool("isBackendCertificateValidationEnabled", plan.IsBackendCertificateValidationEnabled, p.IsBackendCertificateValidationEnabled)
	addBool("isContinuousAccessEvaluationEnabled", plan.IsContinuousAccessEvaluationEnabled, p.IsContinuousAccessEvaluationEnabled)
	addBool("isDeviceAccessEnabled", plan.IsDeviceAccessEnabled, p.IsDeviceAccessEnabled)
	addBool("isDnsResolutionEnabled", plan.IsDnsResolutionEnabled, p.IsDnsResolutionEnabled)
	addBool("isHttpOnlyCookieEnabled", plan.IsHttpOnlyCookieEnabled, p.IsHttpOnlyCookieEnabled)
	addBool("isOnPremPublishingEnabled", plan.IsOnPremPublishingEnabled, p.IsOnPremPublishingEnabled)
	addBool("isPersistentCookieEnabled", plan.IsPersistentCookieEnabled, p.IsPersistentCookieEnabled)
	addBool("isSecureCookieEnabled", plan.IsSecureCookieEnabled, p.IsSecureCookieEnabled)
	addBool("isStateSessionEnabled", plan.IsStateSessionEnabled, p.IsStateSessionEnabled)
	addBool("isTranslateHostHeaderEnabled", plan.IsTranslateHostHeaderEnabled, p.IsTranslateHostHeaderEnabled)
	addBool("isTranslateLinksInBodyEnabled", plan.IsTranslateLinksInBodyEnabled, p.IsTranslateLinksInBodyEnabled)
	addBool("useAlternateUrlForTranslationAndRedirect", plan.UseAlternateUrlForTranslationAndRedirect, p.UseAlternateUrlForTranslationAndRedirect)

	// The Graph beta applications PATCH endpoint rejects the top-level @odata.type
	// emitted by the Kiota Application model for this nested property update.
	return map[string]any{
		"onPremisesPublishing": onPremisesPublishing,
	}
}
