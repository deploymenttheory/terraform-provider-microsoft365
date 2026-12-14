package devicemanagement

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestStateDeviceConfigurationSettingsGraphDefaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		prior    types.String
		response string
		want     string
	}{
		{
			name:     "Android Work SCEP keeps the planned JSON",
			prior:    types.StringValue(`{ "@odata.type": "#microsoft.graph.androidWorkProfileScepCertificateProfile", "hashAlgorithm": "sha2" }`),
			response: `{"@odata.type":"#microsoft.graph.androidWorkProfileScepCertificateProfile","hashAlgorithm":"sha2","keyAlgorithm":null,"eccCurve":null}`,
			want:     `{ "@odata.type": "#microsoft.graph.androidWorkProfileScepCertificateProfile", "hashAlgorithm": "sha2" }`,
		},
		{
			name:     "iOS SCEP can omit its hash algorithm",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.iosScepCertificateProfile"}`),
			response: `{"@odata.type":"#microsoft.graph.iosScepCertificateProfile","keyAlgorithm":null,"eccCurve":null,"hashAlgorithm":null}`,
			want:     `{"@odata.type":"#microsoft.graph.iosScepCertificateProfile"}`,
		},
		{
			name:     "macOS PKCS can omit its key algorithm",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.macOSPkcsCertificateProfile"}`),
			response: `{"@odata.type":"#microsoft.graph.macOSPkcsCertificateProfile","keyAlgorithm":null}`,
			want:     `{"@odata.type":"#microsoft.graph.macOSPkcsCertificateProfile"}`,
		},
		{
			name:     "Android Work restrictions can omit their defaults",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration"}`),
			response: `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":false,"workAccountSetupConfigAuthenticationType":"notEnforced"}`,
			want:     `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration"}`,
		},
		{
			name:     "explicit false stays in state",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":false}`),
			response: `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":false,"workAccountSetupConfigAuthenticationType":"notEnforced"}`,
			want:     `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":false}`,
		},
		{
			name:     "explicit null stays in state",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.iosScepCertificateProfile","keyAlgorithm":null}`),
			response: `{"@odata.type":"#microsoft.graph.iosScepCertificateProfile","keyAlgorithm":null,"eccCurve":null,"hashAlgorithm":null}`,
			want:     `{"@odata.type":"#microsoft.graph.iosScepCertificateProfile","keyAlgorithm":null}`,
		},
		{
			name:     "import keeps non-default values and other remote fields",
			prior:    types.StringNull(),
			response: `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":true,"workAccountSetupConfigAuthenticationType":"notEnforced","otherSetting":null}`,
			want:     `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":true,"otherSetting":null}`,
		},
		{
			name:     "remote changes to configured settings stay visible",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":true}`),
			response: `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":false,"workAccountSetupConfigAuthenticationType":"notEnforced"}`,
			want:     `{"@odata.type":"#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration","isAppInventoryCollectionEnabled":false}`,
		},
		{
			name:     "default matching is scoped to the profile type",
			prior:    types.StringValue(`{"@odata.type":"#microsoft.graph.androidWorkProfileScepCertificateProfile"}`),
			response: `{"@odata.type":"#microsoft.graph.androidWorkProfileScepCertificateProfile","hashAlgorithm":null,"keyAlgorithm":"rsa","eccCurve":null}`,
			want:     `{"@odata.type":"#microsoft.graph.androidWorkProfileScepCertificateProfile","hashAlgorithm":null,"keyAlgorithm":"rsa"}`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var response map[string]any
			require.NoError(t, json.Unmarshal([]byte(test.response), &response))

			got, err := StateDeviceConfigurationSettings(test.prior, response)

			require.NoError(t, err)
			require.Equal(t, test.want, got.ValueString())
		})
	}
}
