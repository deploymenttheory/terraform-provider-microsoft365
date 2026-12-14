package devicemanagement

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/normalize"
)

// StateDeviceConfigurationSettings maps writable template settings, omitting known
// Graph defaults when the prior settings did not specify those properties.
func StateDeviceConfigurationSettings(
	prior types.String,
	response map[string]any,
) (types.String, error) {
	var settings map[string]any
	hasPrior := !prior.IsNull() && !prior.IsUnknown()
	if hasPrior {
		if err := json.Unmarshal([]byte(prior.ValueString()), &settings); err != nil {
			return types.StringNull(), fmt.Errorf("read configured device configuration settings: %w", err)
		}
	}

	omitUnconfiguredDeviceConfigurationDefaults(settings, response)
	normalizeImportedCertificateKeyUsages(response)
	// Graph does not disclose Wi-Fi keys. An explicit false is authoritative when
	// the platform returns preSharedKeyIsSet; otherwise preserve the configured key.
	if key, exists := response["preSharedKey"]; exists && key == nil && response["preSharedKeyIsSet"] != false {
		if value, ok := settings["preSharedKey"].(string); ok {
			response["preSharedKey"] = value
		}
	}
	delete(response, "preSharedKeyIsSet")
	if response["@odata.type"] == "#microsoft.graph.windowsUpdateForBusinessConfiguration" {
		for _, field := range []string{"qualityUpdatesPauseExpiryDateTime", "featureUpdatesPauseExpiryDateTime", "qualityUpdatesRollbackStartDateTime", "featureUpdatesRollbackStartDateTime", "qualityUpdatesPauseStartDate", "featureUpdatesPauseStartDate", "qualityUpdatesWillBeRolledBack", "featureUpdatesWillBeRolledBack"} {
			delete(response, field)
		}
	}
	for _, field := range []string{"id", "displayName", "description", "roleScopeTagIds", "createdDateTime", "lastModifiedDateTime", "version", "supportsScopeTags", "assignments"} {
		delete(response, field)
	}
	for field := range response {
		if strings.HasPrefix(field, "@odata.") && field != "@odata.type" {
			delete(response, field)
		}
	}
	content, err := json.Marshal(response)
	if err != nil {
		return types.StringNull(), fmt.Errorf("serialize device configuration settings: %w", err)
	}
	normalized, err := normalize.JSONAlphabetically(string(content))
	if err != nil {
		return types.StringNull(), fmt.Errorf("normalize device configuration settings: %w", err)
	}
	if hasPrior {
		normalizeImportedCertificateKeyUsages(settings)
		content, err := json.Marshal(settings)
		if err != nil {
			return types.StringNull(), fmt.Errorf("serialize configured device configuration settings: %w", err)
		}
		configured, err := normalize.JSONAlphabetically(string(content))
		if err != nil {
			return types.StringNull(), fmt.Errorf(
				"normalize configured device configuration settings: %w",
				err,
			)
		}
		// Keep the configured representation only when the complete settings are
		// semantically equivalent. A known string must not be rewritten during apply.
		if configured == normalized {
			return prior, nil
		}
	}
	return types.StringValue(normalized), nil
}

// Graph returns these defaults even when the caller omits the corresponding
// properties. Use the same representation for an import with no prior settings.
func omitUnconfiguredDeviceConfigurationDefaults(prior, response map[string]any) {
	var defaults map[string]any
	switch response["@odata.type"] {
	case "#microsoft.graph.iosScepCertificateProfile":
		defaults = map[string]any{"keyAlgorithm": nil, "eccCurve": nil, "hashAlgorithm": nil}
	case "#microsoft.graph.androidDeviceOwnerScepCertificateProfile",
		"#microsoft.graph.androidWorkProfileScepCertificateProfile",
		"#microsoft.graph.aospDeviceOwnerScepCertificateProfile",
		"#microsoft.graph.macOSScepCertificateProfile",
		"#microsoft.graph.windows81SCEPCertificateProfile":
		defaults = map[string]any{"keyAlgorithm": nil, "eccCurve": nil}
	case "#microsoft.graph.androidDeviceOwnerPkcsCertificateProfile",
		"#microsoft.graph.androidWorkProfilePkcsCertificateProfile",
		"#microsoft.graph.aospDeviceOwnerPkcsCertificateProfile",
		"#microsoft.graph.iosPkcsCertificateProfile",
		"#microsoft.graph.macOSPkcsCertificateProfile",
		"#microsoft.graph.windows10PkcsCertificateProfile":
		defaults = map[string]any{"keyAlgorithm": nil}
	case "#microsoft.graph.androidWorkProfileGeneralDeviceConfiguration":
		defaults = map[string]any{
			"isAppInventoryCollectionEnabled":          false,
			"workAccountSetupConfigAuthenticationType": "notEnforced",
		}
	}
	for field, value := range defaults {
		if _, configured := prior[field]; !configured && response[field] == value {
			delete(response, field)
		}
	}
}

func normalizeImportedCertificateKeyUsages(settings map[string]any) {
	switch settings["@odata.type"] {
	case "#microsoft.graph.androidDeviceOwnerImportedPFXCertificateProfile",
		"#microsoft.graph.androidForWorkImportedPFXCertificateProfile":
		// Graph appends Any Purpose on every write, even when it is already
		// present. Identical key usages have the same certificate semantics.
		usages, ok := settings["extendedKeyUsages"].([]any)
		if !ok {
			return
		}
		unique := make([]any, 0, len(usages))
		for _, usage := range usages {
			duplicate := false
			for _, existing := range unique {
				if reflect.DeepEqual(usage, existing) {
					duplicate = true
					break
				}
			}
			if !duplicate {
				unique = append(unique, usage)
			}
		}
		settings["extendedKeyUsages"] = unique
	}
}
