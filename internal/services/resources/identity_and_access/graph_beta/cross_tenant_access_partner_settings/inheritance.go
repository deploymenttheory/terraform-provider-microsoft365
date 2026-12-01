package graphBetaCrossTenantAccessPartnerSettings

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/microsoft/kiota-abstractions-go/serialization"
)

// inheritablePartnerSetting is a top-level partner setting that enforce_default_inheritance restores to the tenant default.
type inheritablePartnerSetting struct {
	terraformName string
	graphName     string
	value         func(*CrossTenantAccessPartnerSettingsResourceModel) types.Object
	// inherited is the body sent to restore inheritance. Nil sends a JSON null.
	inherited serialization.Parsable
}

var inheritablePartnerSettings = []inheritablePartnerSetting{
	{
		terraformName: "b2b_collaboration_inbound",
		graphName:     "b2bCollaborationInbound",
		value:         func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object { return m.B2bCollaborationInbound },
	},
	{
		terraformName: "b2b_collaboration_outbound",
		graphName:     "b2bCollaborationOutbound",
		value:         func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object { return m.B2bCollaborationOutbound },
	},
	{
		terraformName: "b2b_direct_connect_inbound",
		graphName:     "b2bDirectConnectInbound",
		value:         func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object { return m.B2bDirectConnectInbound },
	},
	{
		terraformName: "b2b_direct_connect_outbound",
		graphName:     "b2bDirectConnectOutbound",
		value:         func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object { return m.B2bDirectConnectOutbound },
	},
	{
		terraformName: "inbound_trust",
		graphName:     "inboundTrust",
		value:         func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object { return m.InboundTrust },
	},
	{
		// automaticUserConsentSettings is non-nullable: Graph rejects "automaticUserConsentSettings": null with 400
		// Request_BadRequest on POST and PATCH. A partner created without the setting reads back with both flags null,
		// and PATCHing both flags to null returns 204 and reads back the same, so that object restores inheritance.
		// See tests/responses/validate_create/live_partner_nullable_settings.json.
		terraformName: "automatic_user_consent_settings",
		graphName:     "automaticUserConsentSettings",
		value: func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object {
			return m.AutomaticUserConsentSettings
		},
		inherited: inheritedInboundOutboundPolicy{},
	},
	{
		terraformName: "tenant_restrictions",
		graphName:     "tenantRestrictions",
		value:         func(m *CrossTenantAccessPartnerSettingsResourceModel) types.Object { return m.TenantRestrictions },
	},
}

// inheritedInboundOutboundPolicy serializes an inboundOutboundPolicyConfiguration with both flags null, which is how
// Graph stores automaticUserConsentSettings for a partner that inherits the tenant default.
type inheritedInboundOutboundPolicy struct{}

func (inheritedInboundOutboundPolicy) Serialize(writer serialization.SerializationWriter) error {
	for _, name := range []string{"inboundAllowed", "outboundAllowed"} {
		if err := writer.WriteNullValue(name); err != nil {
			return fmt.Errorf("failed to serialize inherited %s: %w", name, err)
		}
	}
	return nil
}

func (inheritedInboundOutboundPolicy) GetFieldDeserializers() map[string]func(serialization.ParseNode) error {
	return nil
}
