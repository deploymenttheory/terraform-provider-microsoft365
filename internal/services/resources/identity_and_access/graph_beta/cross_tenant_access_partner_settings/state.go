package graphBetaCrossTenantAccessPartnerSettings

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
)

func MapRemoteResourceStateToTerraform(ctx context.Context, data *CrossTenantAccessPartnerSettingsResourceModel, remoteResource graphmodels.CrossTenantAccessPolicyConfigurationPartnerable) {
	if remoteResource == nil {
		tflog.Debug(ctx, "Remote resource is nil")
		return
	}

	tflog.Debug(ctx, "Starting to map remote state to Terraform state")
	// Initialising the new Terraform-only option on refresh avoids a state-only
	// update for users upgrading from a version without inheritance enforcement.
	if data.EnforceDefaultInheritance.IsNull() || data.EnforceDefaultInheritance.IsUnknown() {
		data.EnforceDefaultInheritance = types.BoolValue(false)
	}

	if tenantID := remoteResource.GetTenantId(); tenantID != nil {
		data.ID = types.StringValue(*tenantID)
		data.TenantID = types.StringValue(*tenantID)
	}

	if isServiceProvider := remoteResource.GetIsServiceProvider(); isServiceProvider != nil {
		data.IsServiceProvider = types.BoolValue(*isServiceProvider)
	} else {
		data.IsServiceProvider = types.BoolNull()
	}

	if isInMultiTenantOrganization := remoteResource.GetIsInMultiTenantOrganization(); isInMultiTenantOrganization != nil {
		data.IsInMultiTenantOrganization = types.BoolValue(*isInMultiTenantOrganization)
	} else {
		data.IsInMultiTenantOrganization = types.BoolNull()
	}

	if b2bCollabInbound := remoteResource.GetB2bCollaborationInbound(); b2bCollabInbound != nil {
		data.B2bCollaborationInbound = mapB2BSettingToTerraform(ctx, b2bCollabInbound)
	} else {
		data.B2bCollaborationInbound = types.ObjectNull(getB2BSettingAttrTypes())
	}

	if b2bCollabOutbound := remoteResource.GetB2bCollaborationOutbound(); b2bCollabOutbound != nil {
		data.B2bCollaborationOutbound = mapB2BSettingToTerraform(ctx, b2bCollabOutbound)
	} else {
		data.B2bCollaborationOutbound = types.ObjectNull(getB2BSettingAttrTypes())
	}

	if b2bDirectInbound := remoteResource.GetB2bDirectConnectInbound(); b2bDirectInbound != nil {
		data.B2bDirectConnectInbound = mapB2BSettingToTerraform(ctx, b2bDirectInbound)
	} else {
		data.B2bDirectConnectInbound = types.ObjectNull(getB2BSettingAttrTypes())
	}

	if b2bDirectOutbound := remoteResource.GetB2bDirectConnectOutbound(); b2bDirectOutbound != nil {
		data.B2bDirectConnectOutbound = mapB2BSettingToTerraform(ctx, b2bDirectOutbound)
	} else {
		data.B2bDirectConnectOutbound = types.ObjectNull(getB2BSettingAttrTypes())
	}

	if inboundTrust := remoteResource.GetInboundTrust(); inboundTrust != nil {
		data.InboundTrust = mapInboundTrustToTerraform(ctx, inboundTrust)
	} else {
		data.InboundTrust = types.ObjectNull(getInboundTrustAttrTypes())
	}

	// Graph never returns automaticUserConsentSettings as null: an inherited setting reads back with both flags null.
	// That maps to a null object, as the other inherited settings do, unless the model already holds the object.
	switch autoConsent := remoteResource.GetAutomaticUserConsentSettings(); {
	case autoConsent == nil, isInheritedAutomaticUserConsent(autoConsent) && (data.AutomaticUserConsentSettings.IsNull() || data.AutomaticUserConsentSettings.IsUnknown()):
		data.AutomaticUserConsentSettings = types.ObjectNull(getAutomaticUserConsentAttrTypes())
	default:
		data.AutomaticUserConsentSettings = mapAutomaticUserConsentToTerraform(ctx, autoConsent)
	}

	if tenantRestrictions := remoteResource.GetTenantRestrictions(); tenantRestrictions != nil {
		data.TenantRestrictions = mapTenantRestrictionsToTerraform(ctx, tenantRestrictions)
	} else {
		data.TenantRestrictions = types.ObjectNull(getTenantRestrictionsAttrTypes())
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished mapping resource %s with id %s", ResourceName, data.ID.ValueString()))
}

func mapB2BSettingToTerraform(ctx context.Context, b2bSetting graphmodels.CrossTenantAccessPolicyB2BSettingable) types.Object {
	if b2bSetting == nil {
		return types.ObjectNull(getB2BSettingAttrTypes())
	}

	attrs := map[string]attr.Value{
		"users_and_groups": types.ObjectNull(getTargetConfigurationAttrTypes()),
		"applications":     types.ObjectNull(getTargetConfigurationAttrTypes()),
	}

	if usersAndGroups := b2bSetting.GetUsersAndGroups(); usersAndGroups != nil {
		attrs["users_and_groups"] = mapTargetConfigurationToTerraform(ctx, usersAndGroups)
	}

	if applications := b2bSetting.GetApplications(); applications != nil {
		attrs["applications"] = mapTargetConfigurationToTerraform(ctx, applications)
	}

	obj, diags := types.ObjectValue(getB2BSettingAttrTypes(), attrs)
	if diags.HasError() {
		tflog.Error(ctx, "Failed to create B2B setting object", map[string]any{"diagnostics": diags})
		return types.ObjectNull(getB2BSettingAttrTypes())
	}

	return obj
}

func mapTargetConfigurationToTerraform(ctx context.Context, targetConfig graphmodels.CrossTenantAccessPolicyTargetConfigurationable) types.Object {
	if targetConfig == nil {
		return types.ObjectNull(getTargetConfigurationAttrTypes())
	}

	attrs := map[string]attr.Value{
		"access_type": types.StringNull(),
		"targets":     types.SetNull(types.ObjectType{AttrTypes: getTargetAttrTypes()}),
	}

	if accessType := targetConfig.GetAccessType(); accessType != nil {
		switch *accessType {
		case graphmodels.ALLOWED_CROSSTENANTACCESSPOLICYTARGETCONFIGURATIONACCESSTYPE:
			attrs["access_type"] = types.StringValue("allowed")
		case graphmodels.BLOCKED_CROSSTENANTACCESSPOLICYTARGETCONFIGURATIONACCESSTYPE:
			attrs["access_type"] = types.StringValue("blocked")
		}
	}

	if targets := targetConfig.GetTargets(); len(targets) > 0 {
		targetElements := make([]attr.Value, 0, len(targets))
		for _, target := range targets {
			targetAttrs := map[string]attr.Value{
				"target":      types.StringNull(),
				"target_type": types.StringNull(),
			}

			if targetVal := target.GetTarget(); targetVal != nil {
				targetAttrs["target"] = types.StringValue(*targetVal)
			}

			if targetType := target.GetTargetType(); targetType != nil {
				switch *targetType {
				case graphmodels.USER_CROSSTENANTACCESSPOLICYTARGETTYPE:
					targetAttrs["target_type"] = types.StringValue("user")
				case graphmodels.GROUP_CROSSTENANTACCESSPOLICYTARGETTYPE:
					targetAttrs["target_type"] = types.StringValue("group")
				case graphmodels.APPLICATION_CROSSTENANTACCESSPOLICYTARGETTYPE:
					targetAttrs["target_type"] = types.StringValue("application")
				}
			}

			targetObj, diags := types.ObjectValue(getTargetAttrTypes(), targetAttrs)
			if !diags.HasError() {
				targetElements = append(targetElements, targetObj)
			}
		}

		if len(targetElements) > 0 {
			targetSet, diags := types.SetValue(types.ObjectType{AttrTypes: getTargetAttrTypes()}, targetElements)
			if !diags.HasError() {
				attrs["targets"] = targetSet
			}
		}
	}

	obj, diags := types.ObjectValue(getTargetConfigurationAttrTypes(), attrs)
	if diags.HasError() {
		tflog.Error(ctx, "Failed to create target configuration object", map[string]any{"diagnostics": diags})
		return types.ObjectNull(getTargetConfigurationAttrTypes())
	}

	return obj
}

func mapInboundTrustToTerraform(ctx context.Context, inboundTrust graphmodels.CrossTenantAccessPolicyInboundTrustable) types.Object {
	if inboundTrust == nil {
		return types.ObjectNull(getInboundTrustAttrTypes())
	}

	attrs := map[string]attr.Value{
		"is_mfa_accepted":                           types.BoolNull(),
		"is_compliant_device_accepted":              types.BoolNull(),
		"is_hybrid_azure_ad_joined_device_accepted": types.BoolNull(),
	}

	if isMfaAccepted := inboundTrust.GetIsMfaAccepted(); isMfaAccepted != nil {
		attrs["is_mfa_accepted"] = types.BoolValue(*isMfaAccepted)
	}

	if isCompliantDeviceAccepted := inboundTrust.GetIsCompliantDeviceAccepted(); isCompliantDeviceAccepted != nil {
		attrs["is_compliant_device_accepted"] = types.BoolValue(*isCompliantDeviceAccepted)
	}

	if isHybridAzureADJoinedDeviceAccepted := inboundTrust.GetIsHybridAzureADJoinedDeviceAccepted(); isHybridAzureADJoinedDeviceAccepted != nil {
		attrs["is_hybrid_azure_ad_joined_device_accepted"] = types.BoolValue(*isHybridAzureADJoinedDeviceAccepted)
	}

	obj, diags := types.ObjectValue(getInboundTrustAttrTypes(), attrs)
	if diags.HasError() {
		tflog.Error(ctx, "Failed to create inbound trust object", map[string]any{"diagnostics": diags})
		return types.ObjectNull(getInboundTrustAttrTypes())
	}

	return obj
}

// isInheritedAutomaticUserConsent reports whether automaticUserConsentSettings has both flags null, which is how Graph
// stores a partner that inherits the tenant default.
func isInheritedAutomaticUserConsent(autoConsent graphmodels.InboundOutboundPolicyConfigurationable) bool {
	return autoConsent.GetInboundAllowed() == nil && autoConsent.GetOutboundAllowed() == nil
}

func mapAutomaticUserConsentToTerraform(ctx context.Context, autoConsent graphmodels.InboundOutboundPolicyConfigurationable) types.Object {
	if autoConsent == nil {
		return types.ObjectNull(getAutomaticUserConsentAttrTypes())
	}

	attrs := map[string]attr.Value{
		"inbound_allowed":  types.BoolNull(),
		"outbound_allowed": types.BoolNull(),
	}

	if inboundAllowed := autoConsent.GetInboundAllowed(); inboundAllowed != nil {
		attrs["inbound_allowed"] = types.BoolValue(*inboundAllowed)
	}

	if outboundAllowed := autoConsent.GetOutboundAllowed(); outboundAllowed != nil {
		attrs["outbound_allowed"] = types.BoolValue(*outboundAllowed)
	}

	obj, diags := types.ObjectValue(getAutomaticUserConsentAttrTypes(), attrs)
	if diags.HasError() {
		tflog.Error(ctx, "Failed to create automatic user consent object", map[string]any{"diagnostics": diags})
		return types.ObjectNull(getAutomaticUserConsentAttrTypes())
	}

	return obj
}

func mapTenantRestrictionsToTerraform(ctx context.Context, tenantRestrictions graphmodels.CrossTenantAccessPolicyTenantRestrictionsable) types.Object {
	if tenantRestrictions == nil {
		return types.ObjectNull(getTenantRestrictionsAttrTypes())
	}

	attrs := map[string]attr.Value{
		"users_and_groups": types.ObjectNull(getTargetConfigurationAttrTypes()),
		"applications":     types.ObjectNull(getTargetConfigurationAttrTypes()),
	}

	if usersAndGroups := tenantRestrictions.GetUsersAndGroups(); usersAndGroups != nil {
		attrs["users_and_groups"] = mapTargetConfigurationToTerraform(ctx, usersAndGroups)
	}

	if applications := tenantRestrictions.GetApplications(); applications != nil {
		attrs["applications"] = mapTargetConfigurationToTerraform(ctx, applications)
	}

	obj, diags := types.ObjectValue(getTenantRestrictionsAttrTypes(), attrs)
	if diags.HasError() {
		tflog.Error(ctx, "Failed to create tenant restrictions object", map[string]any{"diagnostics": diags})
		return types.ObjectNull(getTenantRestrictionsAttrTypes())
	}

	return obj
}

func getB2BSettingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"users_and_groups": types.ObjectType{AttrTypes: getTargetConfigurationAttrTypes()},
		"applications":     types.ObjectType{AttrTypes: getTargetConfigurationAttrTypes()},
	}
}

func getTargetConfigurationAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"access_type": types.StringType,
		"targets":     types.SetType{ElemType: types.ObjectType{AttrTypes: getTargetAttrTypes()}},
	}
}

func getTargetAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"target":      types.StringType,
		"target_type": types.StringType,
	}
}

func getInboundTrustAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"is_mfa_accepted":                           types.BoolType,
		"is_compliant_device_accepted":              types.BoolType,
		"is_hybrid_azure_ad_joined_device_accepted": types.BoolType,
	}
}

func getAutomaticUserConsentAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"inbound_allowed":  types.BoolType,
		"outbound_allowed": types.BoolType,
	}
}

func getTenantRestrictionsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"users_and_groups": types.ObjectType{AttrTypes: getTargetConfigurationAttrTypes()},
		"applications":     types.ObjectType{AttrTypes: getTargetConfigurationAttrTypes()},
	}
}
