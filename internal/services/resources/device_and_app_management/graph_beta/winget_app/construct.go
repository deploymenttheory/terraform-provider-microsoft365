package graphBetaWinGetApp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models"

	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors"
	sharedConstructors "github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/constructors/graph_beta/device_and_app_management"
	"github.com/deploymenttheory/terraform-provider-microsoft365/internal/services/common/convert"
	utils "github.com/deploymenttheory/terraform-provider-microsoft365/internal/utilities/common"
)

var errIncompleteStoreMetadata = errors.New("incomplete Microsoft Store app metadata")

// constructResource uses a nil prior state to build a create request.
func constructResource(ctx context.Context, data, prior *WinGetAppResourceModel) (graphmodels.WinGetAppable, error) {
	isUpdate := prior != nil
	tflog.Debug(ctx, fmt.Sprintf("Constructing %s resource from model (isUpdate: %t)", ResourceName, isUpdate))

	requestBody := graphmodels.NewWinGetApp()
	if !isUpdate {
		packageID := strings.ToUpper(data.PackageIdentifier.ValueString())
		requestBody.SetPackageIdentifier(&packageID)
		requestBody.SetAdditionalData(map[string]any{"repositoryType": "microsoftStore"})

		if data.AutomaticallyGenerateMetadata.ValueBool() {
			if err := applyStoreMetadata(ctx, data, requestBody); err != nil {
				return nil, err
			}
		}

		if data.InstallExperience != nil {
			installExperience := graphmodels.NewWinGetAppInstallExperience()
			if err := convert.FrameworkToGraphEnum(data.InstallExperience.RunAsAccount,
				graphmodels.ParseRunAsAccountType, installExperience.SetRunAsAccount); err != nil {
				return nil, fmt.Errorf("set WinGet install experience run_as_account: %w", err)
			}
			requestBody.SetInstallExperience(installExperience)
		}
	}

	convert.FrameworkToGraphString(data.Description, requestBody.SetDescription)
	convert.FrameworkToGraphString(data.Publisher, requestBody.SetPublisher)
	convert.FrameworkToGraphString(data.DisplayName, requestBody.SetDisplayName)
	convert.FrameworkToGraphBool(data.IsFeatured, requestBody.SetIsFeatured)
	convert.FrameworkToGraphString(data.PrivacyInformationUrl, requestBody.SetPrivacyInformationUrl)
	convert.FrameworkToGraphString(data.InformationUrl, requestBody.SetInformationUrl)
	convert.FrameworkToGraphString(data.Owner, requestBody.SetOwner)
	convert.FrameworkToGraphString(data.Developer, requestBody.SetDeveloper)
	convert.FrameworkToGraphString(data.Notes, requestBody.SetNotes)
	convert.FrameworkToGraphString(data.ManifestHash, requestBody.SetManifestHash)

	// Graph keeps omitted values on PATCH. Clear removed optional fields with explicit nulls.
	if isUpdate {
		clearRemoved := func(planned, previous types.String, setter func(*string)) {
			if planned.IsNull() && !previous.IsNull() {
				setter(nil)
			}
		}
		clearRemoved(data.PrivacyInformationUrl, prior.PrivacyInformationUrl, requestBody.SetPrivacyInformationUrl)
		clearRemoved(data.InformationUrl, prior.InformationUrl, requestBody.SetInformationUrl)
		clearRemoved(data.Owner, prior.Owner, requestBody.SetOwner)
		clearRemoved(data.Developer, prior.Developer, requestBody.SetDeveloper)
		clearRemoved(data.Notes, prior.Notes, requestBody.SetNotes)
	}
	if err := applyConfiguredIcon(data.LargeIcon, requestBody); err != nil {
		return nil, err
	}

	if err := convert.FrameworkToGraphStringSet(ctx, data.RoleScopeTagIds, requestBody.SetRoleScopeTagIds); err != nil {
		return nil, fmt.Errorf("set WinGet app role scope tags: %w", err)
	}

	if err := constructors.DebugLogGraphObject(ctx, fmt.Sprintf("Final JSON to be sent to Graph API for resource %s", ResourceName), requestBody); err != nil {
		tflog.Error(ctx, "Failed to debug log object", map[string]any{"error": err.Error()})
	}

	tflog.Debug(ctx, fmt.Sprintf("Finished constructing %s resource", ResourceName))

	return requestBody, nil
}

func applyStoreMetadata(ctx context.Context, data *WinGetAppResourceModel, app graphmodels.WinGetAppable) error {
	needsTitle := data.DisplayName.IsNull() || data.DisplayName.IsUnknown()
	needsDescription := data.Description.IsNull() || data.Description.IsUnknown()
	iconValue, _ := data.LargeIcon.Attributes()["value"].(types.String)
	needsIcon := iconValue.IsNull() || iconValue.IsUnknown()
	packageID := data.PackageIdentifier.ValueString()

	if needsTitle || needsDescription || needsIcon {
		details, err := fetchStoreAppDetails(ctx, packageID)
		if err != nil {
			if needsTitle || needsDescription {
				return fmt.Errorf("fetch Microsoft Store details for %q: %w", packageID, err)
			}
			tflog.Warn(ctx, "Could not look up the Microsoft Store app icon", map[string]any{"error": err.Error()})
		}
		if needsTitle {
			if details.title == "" {
				return fmt.Errorf("%w for %q: display_name", errIncompleteStoreMetadata, packageID)
			}
			app.SetDisplayName(&details.title)
		}
		if needsDescription {
			if details.description == "" {
				return fmt.Errorf("%w for %q: description", errIncompleteStoreMetadata, packageID)
			}
			app.SetDescription(&details.description)
		}
		if needsIcon && details.imageURL != "" {
			contents, err := utils.DownloadImage(details.imageURL)
			if err != nil {
				tflog.Warn(ctx, "Could not download the Microsoft Store app icon", map[string]any{"error": err.Error()})
			} else {
				app.SetLargeIcon(sharedConstructors.ConstructMobileAppIconFromBytes(contents, "image/png"))
			}
		}
	}

	if data.Publisher.IsNull() || data.Publisher.IsUnknown() {
		publisher, err := fetchStorePublisher(ctx, packageID)
		if err != nil {
			return err
		}
		app.SetPublisher(&publisher)
	}
	return nil
}

func applyConfiguredIcon(icon types.Object, app graphmodels.WinGetAppable) error {
	attributes := icon.Attributes()
	value, _ := attributes["value"].(types.String)
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	contents, err := base64.StdEncoding.DecodeString(value.ValueString())
	if err != nil {
		return fmt.Errorf("decode WinGet large_icon.value: %w", err)
	}
	mimeType, _ := attributes["type"].(types.String)
	app.SetLargeIcon(sharedConstructors.ConstructMobileAppIconFromBytes(contents, mimeType.ValueString()))
	return nil
}
