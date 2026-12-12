package graphBetaWinGetApp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
	utils "github.com/deploymenttheory/terraform-provider-microsoft365/internal/utilities/common"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"
)

// errInvalidLargeIcon is returned when large_icon.value is not valid base64.
var errInvalidLargeIcon = errors.New("failed to decode large_icon base64")

// constructResource constructs a WinGetApp resource using data from the Terraform model.
// It fetches additional details from the Microsoft Store using FetchStoreAppDetails.
func constructResource(ctx context.Context, data *WinGetAppResourceModel, isUpdate bool) (graphmodels.WinGetAppable, error) {
	tflog.Debug(ctx, fmt.Sprintf("Constructing %s resource from model (isUpdate: %t)", ResourceName, isUpdate))

	requestBody := graphmodels.NewWinGetApp()

	if !isUpdate {
		packageIdentifier := data.PackageIdentifier.ValueString()
		upperPackageIdentifier := strings.ToUpper(packageIdentifier)
		requestBody.SetPackageIdentifier(&upperPackageIdentifier)

		// Fetch metadata from the Microsoft Store using the packageIdentifier if AutomaticallyGenerateMetadata is true
		if data.AutomaticallyGenerateMetadata.ValueBool() {
			title, imageURL, description, publisher, err := FetchStoreAppDetails(ctx, packageIdentifier)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch store details for packageIdentifier '%s': %v", packageIdentifier, err)
			}

			// A publisher set in config overrides the store value below, so a failed manifest lookup is fine then.
			configPublisher := !data.Publisher.IsNull() && !data.Publisher.IsUnknown() && data.Publisher.ValueString() != ""
			if title == "" || description == "" || (publisher == "" && !configPublisher) {
				return nil, fmt.Errorf("incomplete store details for packageIdentifier '%s'. Missing required fields: Title='%s', Description='%s', Publisher='%s'", packageIdentifier, title, description, publisher)
			}

			requestBody.SetDisplayName(&title)
			requestBody.SetDescription(&description)
			requestBody.SetPublisher(&publisher)

			if imageURL != "" {
				iconBytes, err := utils.DownloadImage(imageURL)
				if err != nil {
					tflog.Warn(ctx, fmt.Sprintf("Failed to download icon image from URL '%s': %v", imageURL, err))
				} else {
					largeIcon := graphmodels.NewMimeContent()
					iconType := "image/png"
					largeIcon.SetTypeEscaped(&iconType)
					largeIcon.SetValue(iconBytes)
					requestBody.SetLargeIcon(largeIcon)
				}
			}
		}

		// Fields that are idempotent and should only be set during creation
		if data.InstallExperience != nil && !data.InstallExperience.RunAsAccount.IsNull() {
			installExperience := graphmodels.NewWinGetAppInstallExperience()
			runAsAccount := data.InstallExperience.RunAsAccount.ValueString()
			switch runAsAccount {
			case "system":
				systemAccount := graphmodels.SYSTEM_RUNASACCOUNTTYPE
				installExperience.SetRunAsAccount(&systemAccount)
			case "user":
				userAccount := graphmodels.USER_RUNASACCOUNTTYPE
				installExperience.SetRunAsAccount(&userAccount)
			default:
				// This should never happen due to schema validation
				return nil, fmt.Errorf("invalid run_as_account value: %s. Expected 'system' or 'user'", runAsAccount)
			}
			requestBody.SetInstallExperience(installExperience)
		}
	}

	// display_name, description, publisher and large_icon are sent whenever the plan has a known value,
	// on both create and update and whatever automatically_generate_metadata is set to:
	//   - On create with automatically_generate_metadata = true, a value set in config overrides the one
	//     fetched from the store above. Otherwise the app would be created with the store value and the
	//     read-back would not match the config.
	//   - On update the store is never queried, so these fields have to come from the plan. Values the
	//     config leaves out are kept from state by UseStateForUnknown, so re-sending them is a no-op.
	convert.FrameworkToGraphString(data.Description, requestBody.SetDescription)
	convert.FrameworkToGraphString(data.Publisher, requestBody.SetPublisher)
	convert.FrameworkToGraphString(data.DisplayName, requestBody.SetDisplayName)

	// Only send large_icon when its value is known. Otherwise an icon without bytes would replace the one
	// downloaded from the store on create.
	if !data.LargeIcon.IsNull() && !data.LargeIcon.IsUnknown() {
		iconData := data.LargeIcon.Attributes()
		if valueVal, ok := iconData["value"].(types.String); ok && !valueVal.IsNull() && !valueVal.IsUnknown() {
			iconBytes, err := base64.StdEncoding.DecodeString(valueVal.ValueString())
			if err != nil {
				return nil, fmt.Errorf("%w: %w", errInvalidLargeIcon, err)
			}

			iconType := "image/png"
			if typeVal, ok := iconData["type"].(types.String); ok && !typeVal.IsNull() && !typeVal.IsUnknown() && typeVal.ValueString() != "" {
				iconType = typeVal.ValueString()
			}

			largeIcon := graphmodels.NewMimeContent()
			largeIcon.SetTypeEscaped(&iconType)
			largeIcon.SetValue(iconBytes)
			requestBody.SetLargeIcon(largeIcon)
		}
	}

	convert.FrameworkToGraphBool(data.IsFeatured, requestBody.SetIsFeatured)
	// These attributes are Optional only. When one is removed from config the plan holds null, and
	// leaving it out of the PATCH would keep the old remote value, so on update it is sent as an
	// explicit null to clear it.
	optionalStrings := []struct {
		value  types.String
		setter func(*string)
	}{
		{data.PrivacyInformationUrl, requestBody.SetPrivacyInformationUrl},
		{data.InformationUrl, requestBody.SetInformationUrl},
		{data.Owner, requestBody.SetOwner},
		{data.Developer, requestBody.SetDeveloper},
		{data.Notes, requestBody.SetNotes},
	}
	for _, field := range optionalStrings {
		if isUpdate && field.value.IsNull() {
			field.setter(nil)
			continue
		}
		convert.FrameworkToGraphString(field.value, field.setter)
	}
	convert.FrameworkToGraphString(data.ManifestHash, requestBody.SetManifestHash)

	if err := convert.FrameworkToGraphStringSet(ctx, data.RoleScopeTagIds, requestBody.SetRoleScopeTagIds); err != nil {
		return nil, fmt.Errorf("failed to set role scope tags: %s", err)
	}

	// repositoryType can only be set when the app is created. Graph rejects it in a PATCH with
	// "The property 'RepositoryType' cannot be patched.", so it is left out of update requests.
	if !isUpdate {
		requestBody.SetAdditionalData(map[string]any{
			"repositoryType": "microsoftStore",
		})
	}

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{
			"error": err.Error(),
		})
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished constructing %s resource", ResourceName))

	return requestBody, nil
}
