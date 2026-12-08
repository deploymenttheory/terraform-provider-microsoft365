package constructors_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	settingsconstructors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors/graph_beta/device_management"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflogtest"
	"github.com/microsoft/kiota-abstractions-go/serialization"
	"github.com/microsoft/kiota-abstractions-go/store"
	jsonserialization "github.com/microsoft/kiota-serialization-json-go"
	"github.com/microsoftgraph/msgraph-beta-sdk-go/applications"
	betamodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
	models "github.com/microsoftgraph/msgraph-sdk-go/models"
	"github.com/stretchr/testify/require"
)

// Exercise the public logger with request shapes used by the project's resource
// constructors, including the exact tracked-null pattern from issue #5066.
func TestDebugLogGraphObject_ProjectExamples(t *testing.T) {
	tests := []struct {
		name  string
		build func(*testing.T) (serialization.Parsable, []store.BackingStore)
		want  string
	}{
		{
			name: "conditional_access_tracked_null_agent_lists",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				policy, clients, backing := conditionalAccessExample()
				clients.SetIncludeAgentIdServicePrincipals(nil)
				clients.SetExcludeAgentIdServicePrincipals(nil)
				return policy, backing
			},
			want: `{"@odata.type":"#microsoft.graph.conditionalAccessPolicy","conditions":{"clientApplications":{"includeAgentIdServicePrincipals":null,"excludeAgentIdServicePrincipals":null,"servicePrincipalFilter":{"mode":"include","rule":"CustomSecurityAttribute.ServicePrincipals_environment -eq \"production\""}}}}`,
		},
		{
			name: "conditional_access_omitted_agent_lists",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				policy, _, backing := conditionalAccessExample()
				return policy, backing
			},
			want: `{"@odata.type":"#microsoft.graph.conditionalAccessPolicy","conditions":{"clientApplications":{"servicePrincipalFilter":{"mode":"include","rule":"CustomSecurityAttribute.ServicePrincipals_environment -eq \"production\""}}}}`,
		},
		{
			name: "conditional_access_explicit_empty_agent_lists",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				policy, clients, backing := conditionalAccessExample()
				clients.SetIncludeAgentIdServicePrincipals([]string{})
				clients.SetExcludeAgentIdServicePrincipals([]string{})
				return policy, backing
			},
			want: `{"@odata.type":"#microsoft.graph.conditionalAccessPolicy","conditions":{"clientApplications":{"includeAgentIdServicePrincipals":[],"excludeAgentIdServicePrincipals":[],"servicePrincipalFilter":{"mode":"include","rule":"CustomSecurityAttribute.ServicePrincipals_environment -eq \"production\""}}}}`,
		},
		{
			name: "conditional_access_configured_agent_lists",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				policy, clients, backing := conditionalAccessExample()
				clients.SetIncludeAgentIdServicePrincipals([]string{"All"})
				clients.SetExcludeAgentIdServicePrincipals([]string{"14ddb4bd-2aee-4603-86d2-467e438cda0a"})
				return policy, backing
			},
			want: `{"@odata.type":"#microsoft.graph.conditionalAccessPolicy","conditions":{"clientApplications":{"includeAgentIdServicePrincipals":["All"],"excludeAgentIdServicePrincipals":["14ddb4bd-2aee-4603-86d2-467e438cda0a"],"servicePrincipalFilter":{"mode":"include","rule":"CustomSecurityAttribute.ServicePrincipals_environment -eq \"production\""}}}}`,
		},
		{
			// applications/graph_beta/application_identifier_uri builds this PATCH.
			name: "application_identifier_uri_update",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				application := betamodels.NewApplication()
				application.SetIdentifierUris([]string{"api://existing", "api://new"})
				return application, backingStores(application)
			},
			want: `{"@odata.type":"#microsoft.graph.application","identifierUris":["api://existing","api://new"]}`,
		},
		{
			name: "application_identifier_uri_remove_last_uri",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				application := betamodels.NewApplication()
				application.SetIdentifierUris([]string{})
				return application, backingStores(application)
			},
			want: `{"@odata.type":"#microsoft.graph.application","identifierUris":[]}`,
		},
		{
			// Use the real shared Settings Catalog constructor and its camera
			// choice fixture, rather than a hand-written serializer substitute.
			name: "settings_catalog_choice_with_empty_children",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				settings := settingsconstructors.ConstructSettingsCatalogSettings(context.Background(), types.StringValue(`{"settings":[{"settingInstance":{"@odata.type":"#microsoft.graph.deviceManagementConfigurationChoiceSettingInstance","settingDefinitionId":"device_vendor_msft_policy_config_camera_allowcamera","choiceSettingValue":{"value":"device_vendor_msft_policy_config_camera_allowcamera_1","children":[]}}}]}`))
				require.Len(t, settings, 1)
				instance := settings[0].GetSettingInstance().(betamodels.DeviceManagementConfigurationChoiceSettingInstanceable)
				return settings[0], backingStores(settings[0], instance, instance.GetChoiceSettingValue())
			},
			want: `{"settingInstance":{"@odata.type":"#microsoft.graph.deviceManagementConfigurationChoiceSettingInstance","settingDefinitionId":"device_vendor_msft_policy_config_camera_allowcamera","choiceSettingValue":{"@odata.type":"#microsoft.graph.deviceManagementConfigurationChoiceSettingValue","value":"device_vendor_msft_policy_config_camera_allowcamera_1","children":[]}}}`,
		},
		{
			// conditional_access_policy uses additional data for this enum value
			// until the SDK supports it, and null to clear session controls.
			name: "conditional_access_additional_data_enum_and_clear",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				policy := betamodels.NewConditionalAccessPolicy()
				controls := betamodels.NewConditionalAccessSessionControls()
				frequency := betamodels.NewSignInFrequencySessionControl()
				frequency.SetIsEnabled(new(true))
				frequency.SetAdditionalData(map[string]any{"frequencyInterval": "everyTimeStrict"})
				controls.SetSignInFrequency(frequency)
				controls.SetAdditionalData(map[string]any{"persistentBrowser": nil})
				policy.SetSessionControls(controls)
				return policy, backingStores(policy, controls, frequency)
			},
			want: `{"@odata.type":"#microsoft.graph.conditionalAccessPolicy","sessionControls":{"persistentBrowser":null,"signInFrequency":{"@odata.type":"#microsoft.graph.signInFrequencySessionControl","isEnabled":true,"frequencyInterval":"everyTimeStrict"}}}`,
		},
		{
			// device_management/graph_v1.0/device_configuration_assignment.
			name: "v1_device_configuration_group_assignment",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				assignment := models.NewDeviceConfigurationAssignment()
				target := models.NewGroupAssignmentTarget()
				target.SetGroupId(new("14ddb4bd-2aee-4603-86d2-467e438cda0a"))
				assignment.SetTarget(target)
				return assignment, backingStores(assignment, target)
			},
			want: `{"target":{"@odata.type":"#microsoft.graph.groupAssignmentTarget","groupId":"14ddb4bd-2aee-4603-86d2-467e438cda0a"}}`,
		},
		{
			// windows_365/graph_v1.0/cloud_pc_device_image maps these strings.
			name: "v1_cloud_pc_image_escaped_and_unicode_strings",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				image := models.NewCloudPcDeviceImage()
				image.SetDisplayName(new("Image \"production\"\nC:\\images\\日本語 <preview>"))
				image.SetSourceImageResourceId(new("/subscriptions/example/images/test"))
				image.SetVersion(new("1.0.0"))
				return image, backingStores(image)
			},
			want: `{"displayName":"Image \"production\"\nC:\\images\\日本語 <preview>","sourceImageResourceId":"/subscriptions/example/images/test","version":"1.0.0"}`,
		},
		{
			// application_certificate_credential preserves existing credentials
			// alongside the new certificate, including base64 key material.
			name: "application_certificate_sibling_models_and_binary_key",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				application := betamodels.NewApplication()
				existing := betamodels.NewKeyCredential()
				existing.SetDisplayName(new("existing"))
				added := betamodels.NewKeyCredential()
				added.SetDisplayName(new("added"))
				added.SetKey([]byte{0, 1, 2, 255})
				application.SetKeyCredentials([]betamodels.KeyCredentialable{existing, added})
				existing.GetBackingStore().SetReturnOnlyChangedValues(true)
				added.GetBackingStore().SetInitializationCompleted(false)
				return application, backingStores(application, existing, added)
			},
			want: `{"@odata.type":"#microsoft.graph.application","keyCredentials":[{"displayName":"existing"},{"displayName":"added","key":"AAEC/w=="}]}`,
		},
		{
			name: "application_certificate_remove_last_credential",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				application := betamodels.NewApplication()
				application.SetKeyCredentials([]betamodels.KeyCredentialable{})
				return application, backingStores(application)
			},
			want: `{"@odata.type":"#microsoft.graph.application","keyCredentials":[]}`,
		},
		{
			// The resource deliberately avoids this invalid Graph payload. The
			// logger must expose a tracked null accurately rather than hide it.
			name: "application_certificate_tracked_null_is_visible",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				application := betamodels.NewApplication()
				application.SetKeyCredentials(nil)
				return application, backingStores(application)
			},
			want: `{"@odata.type":"#microsoft.graph.application","keyCredentials":null}`,
		},
		{
			name: "application_certificate_shared_child_reference",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				application := betamodels.NewApplication()
				credential := betamodels.NewKeyCredential()
				credential.SetDisplayName(new("shared"))
				credential.GetBackingStore().SetReturnOnlyChangedValues(true)
				application.SetKeyCredentials([]betamodels.KeyCredentialable{credential, credential})
				return application, backingStores(application, credential)
			},
			want: `{"@odata.type":"#microsoft.graph.application","keyCredentials":[{"displayName":"shared"},{"displayName":"shared"}]}`,
		},
		{
			// token_lifetime_policy sends JSON documents as strings, not nested
			// objects. Explicit false is also a meaningful Graph value.
			name: "token_lifetime_definition_string_and_false",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				policy := betamodels.NewTokenLifetimePolicy()
				policy.SetDefinition([]string{`{"TokenLifetimePolicy":{"Version":1,"AccessTokenLifetime":"01:00:00"}}`})
				policy.SetIsOrganizationDefault(new(false))
				return policy, backingStores(policy)
			},
			want: `{"@odata.type":"#microsoft.graph.tokenLifetimePolicy","definition":["{\"TokenLifetimePolicy\":{\"Version\":1,\"AccessTokenLifetime\":\"01:00:00\"}}"],"isOrganizationDefault":false}`,
		},
		{
			// cross_tenant_access_partner_settings/inheritance.go uses a plain
			// Parsable for this live-verified inheritance shape, without a store.
			name: "non_backed_inherited_consent_serializer",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				return inheritedConsentExample{}, nil
			},
			want: `{"inboundAllowed":null,"outboundAllowed":null}`,
		},
		{
			// applications/graph_beta/application_password_credential wraps a
			// nested model in a generated action request body.
			name: "application_add_password_action_body",
			build: func(t *testing.T) (serialization.Parsable, []store.BackingStore) {
				body := applications.NewItemAddPasswordPostRequestBody()
				credential := betamodels.NewPasswordCredential()
				credential.SetDisplayName(new("CI credential"))
				start := time.Date(2026, time.December, 8, 0, 0, 0, 0, time.UTC)
				credential.SetStartDateTime(&start)
				body.SetPasswordCredential(credential)
				return body, backingStores(body, credential)
			},
			want: `{"passwordCredential":{"displayName":"CI credential","startDateTime":"2026-12-08T00:00:00Z"}}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			model, backing := tc.build(t)
			assertDebugMatchesRequest(t, model, backing, tc.want)
		})
	}
}

func TestDebugLogGraphObject_ModelMutationsRemainVisible(t *testing.T) {
	application := betamodels.NewApplication()
	for _, tc := range []struct {
		name string
		uris []string
		want string
	}{
		{"add", []string{"api://one", "api://two"}, `{"@odata.type":"#microsoft.graph.application","identifierUris":["api://one","api://two"]}`},
		{"remove_one", []string{"api://two"}, `{"@odata.type":"#microsoft.graph.application","identifierUris":["api://two"]}`},
		{"remove_last", []string{}, `{"@odata.type":"#microsoft.graph.application","identifierUris":[]}`},
		{"tracked_clear", nil, `{"@odata.type":"#microsoft.graph.application","identifierUris":null}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			application.SetIdentifierUris(tc.uris)
			assertDebugMatchesRequest(t, application, backingStores(application), tc.want)
		})
	}
}

func TestDebugLogGraphObject_CollectionFailurePreservesAllSiblings(t *testing.T) {
	for invalidIndex := range 3 {
		t.Run(fmt.Sprintf("invalid_child_%d", invalidIndex), func(t *testing.T) {
			application := betamodels.NewApplication()
			credentials := make([]betamodels.KeyCredentialable, 3)
			for i := range credentials {
				credential := betamodels.NewKeyCredential()
				credential.SetDisplayName(new(fmt.Sprintf("certificate %d", i)))
				credential.GetBackingStore().SetInitializationCompleted(i%2 == 0)
				credential.GetBackingStore().SetReturnOnlyChangedValues(i%2 != 0)
				credentials[i] = credential
			}
			// Assign the unsupported value while tracking is enabled, then restore
			// the child's original flag. Siblings before and after it must survive.
			invalid := credentials[invalidIndex]
			initialized := invalid.GetBackingStore().GetInitializationCompleted()
			invalid.GetBackingStore().SetInitializationCompleted(true)
			invalid.SetAdditionalData(map[string]any{"unsupported": make(chan int)})
			invalid.GetBackingStore().SetInitializationCompleted(initialized)
			application.SetKeyCredentials(credentials)
			backing := backingStores(application, credentials[0], credentials[1], credentials[2])
			before := snapshotBackingStores(backing)
			var output bytes.Buffer
			ctx := tflogtest.RootLogger(context.Background(), &output)
			var unsupported *json.UnsupportedTypeError
			require.ErrorAs(t, constructors.DebugLogGraphObject(ctx, "invalid certificate collection", application), &unsupported)
			require.Empty(t, output.String())
			require.Equal(t, before, snapshotBackingStores(backing))
		})
	}
}

// Matches the plain serializer used for inherited automatic user consent in
// cross_tenant_access_partner_settings. It intentionally has no backing store.
type inheritedConsentExample struct{}

func (inheritedConsentExample) GetFieldDeserializers() map[string]func(serialization.ParseNode) error {
	return nil
}

func (inheritedConsentExample) Serialize(writer serialization.SerializationWriter) error {
	for _, field := range []string{"inboundAllowed", "outboundAllowed"} {
		if err := writer.WriteNullValue(field); err != nil {
			return fmt.Errorf("serialize inherited consent %s: %w", field, err)
		}
	}
	return nil
}

func TestDebugLogGraphObject_NilObjectDoesNotLogPartialJSON(t *testing.T) {
	var output bytes.Buffer
	ctx := tflogtest.RootLogger(context.Background(), &output)
	err := constructors.DebugLogGraphObject(ctx, "nil request", nil)
	var syntaxError *json.SyntaxError
	require.ErrorAs(t, err, &syntaxError)
	require.Empty(t, output.String())
}

func TestDebugLogGraphObject_PatchPreservesBackingStoreState(t *testing.T) {
	for _, initialized := range []bool{false, true} {
		for _, changedOnly := range []bool{false, true} {
			t.Run(fmt.Sprintf("initialized=%t/changedOnly=%t", initialized, changedOnly), func(t *testing.T) {
				// OAuth2 permission grant PATCHes send scope without immutable
				// client/resource IDs. Simulate loaded fields followed by a change.
				grant := betamodels.NewOAuth2PermissionGrant()
				backing := grant.GetBackingStore()
				backing.SetInitializationCompleted(false)
				grant.SetClientId(new("unchanged-client"))
				grant.SetResourceId(new("unchanged-resource"))
				grant.SetScope(new("User.Read"))
				backing.SetInitializationCompleted(true)
				grant.SetScope(new("User.Read Directory.Read.All"))
				grant.SetPrincipalId(nil)
				backing.SetInitializationCompleted(initialized)
				backing.SetReturnOnlyChangedValues(changedOnly)
				assertDebugMatchesRequest(t, grant, backingStores(grant), `{"scope":"User.Read Directory.Read.All","principalId":null}`)
			})
		}
	}
}

func TestDebugLogGraphObject_SerializationErrorRestoresNestedState(t *testing.T) {
	for _, initialized := range []bool{false, true} {
		for _, changedOnly := range []bool{false, true} {
			t.Run(fmt.Sprintf("initialized=%t/changedOnly=%t", initialized, changedOnly), func(t *testing.T) {
				policy, clients, backing := conditionalAccessExample()
				// An unsupported additional-data value forces the real SDK writer
				// to fail inside a nested filter, after entering all parent models.
				clients.GetServicePrincipalFilter().SetAdditionalData(map[string]any{"unsupported": make(chan int)})
				for i, current := range backing {
					current.SetInitializationCompleted(initialized != (i%2 == 0))
					current.SetReturnOnlyChangedValues(changedOnly != (i%2 == 0))
				}
				before := snapshotBackingStores(backing)
				var output bytes.Buffer
				ctx := tflogtest.RootLogger(context.Background(), &output)
				err := constructors.DebugLogGraphObject(ctx, "invalid request", policy)
				var unsupported *json.UnsupportedTypeError
				require.ErrorAs(t, err, &unsupported)
				require.Empty(t, output.String(), "failed serialization must not log a partial payload")
				require.Equal(t, before, snapshotBackingStores(backing))

				// A later independent call must not inherit pooled writer callbacks
				// or state left behind by the failed serialization.
				image := models.NewCloudPcDeviceImage()
				image.SetDisplayName(new("after failure"))
				assertDebugMatchesRequest(t, image, backingStores(image), `{"displayName":"after failure"}`)
			})
		}
	}
}

func conditionalAccessExample() (*betamodels.ConditionalAccessPolicy, *betamodels.ConditionalAccessClientApplications, []store.BackingStore) {
	policy := betamodels.NewConditionalAccessPolicy()
	conditions := betamodels.NewConditionalAccessConditionSet()
	clients := betamodels.NewConditionalAccessClientApplications()
	filter := betamodels.NewConditionalAccessFilter()
	filter.SetMode(new(betamodels.INCLUDE_FILTERMODE))
	filter.SetRule(new(`CustomSecurityAttribute.ServicePrincipals_environment -eq "production"`))
	clients.SetServicePrincipalFilter(filter)
	conditions.SetClientApplications(clients)
	policy.SetConditions(conditions)
	return policy, clients, backingStores(policy, conditions, clients, filter)
}

func backingStores(models ...store.BackedModel) []store.BackingStore {
	result := make([]store.BackingStore, 0, len(models))
	for _, model := range models {
		result = append(result, model.GetBackingStore())
	}
	return result
}

type backingStoreSnapshot struct {
	initialized bool
	changedOnly bool
	nullKeys    []string
	values      map[string]any
}

func snapshotBackingStores(backing []store.BackingStore) []backingStoreSnapshot {
	result := make([]backingStoreSnapshot, 0, len(backing))
	for _, current := range backing {
		nullKeys := current.EnumerateKeysForValuesChangedToNil()
		slices.Sort(nullKeys)
		result = append(result, backingStoreSnapshot{
			initialized: current.GetInitializationCompleted(),
			changedOnly: current.GetReturnOnlyChangedValues(),
			nullKeys:    nullKeys,
			values:      current.Enumerate(),
		})
	}
	return result
}

func assertDebugMatchesRequest(t *testing.T, model serialization.Parsable, backing []store.BackingStore, want string) {
	t.Helper()
	before := snapshotBackingStores(backing)
	for range 2 {
		var output bytes.Buffer
		ctx := tflogtest.RootLogger(context.Background(), &output)
		require.NoError(t, constructors.DebugLogGraphObject(ctx, "Graph request snapshot", model))
		entries, err := tflogtest.MultilineJSONDecode(&output)
		require.NoError(t, err)
		require.Len(t, entries, 1)
		require.Equal(t, "Graph request snapshot", entries[0]["@message"])
		logged, ok := entries[0]["json"].(string)
		require.True(t, ok, "the log must contain a JSON string field")
		require.JSONEq(t, want, logged)
		require.Equal(t, before, snapshotBackingStores(backing), "logging must preserve every nested backing store")
	}

	// Use Kiota's actual request serializer as the oracle, after logging twice.
	// Explicit expected JSON above independently locks down null/[]/omission.
	for range 2 {
		factory := store.NewBackingStoreSerializationWriterProxyFactory(jsonserialization.NewJsonSerializationWriterFactory())
		writer, err := factory.GetSerializationWriter("application/json")
		require.NoError(t, err)
		require.NoError(t, writer.WriteObjectValue("", model))
		content, err := writer.GetSerializedContent()
		require.NoError(t, err)
		require.NoError(t, writer.Close())
		require.JSONEq(t, want, string(content), "logging must leave the subsequent request intact")
	}
}
