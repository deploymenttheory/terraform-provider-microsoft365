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
	creating := prior == nil
	tflog.Debug(ctx, fmt.Sprintf("Constructing %s resource from model (isUpdate: %t)", ResourceName, !creating))

	requestBody := graphmodels.NewWinGetApp()
	if creating {
		// Terraform string fields in the empty prior model are null.
		prior = &WinGetAppResourceModel{}
		packageID := strings.ToUpper(data.PackageIdentifier.ValueString())
		requestBody.SetPackageIdentifier(&packageID)
		requestBody.SetAdditionalData(map[string]any{"repositoryType": "microsoftStore"})

		if data.AutomaticallyGenerateMetadata.ValueBool() {
			if err := applyStoreMetadata(ctx, data, requestBody); err != nil {
				return nil, err
			}
		}

		if data.InstallExperience != nil {
			account := data.InstallExperience.RunAsAccount
			if !account.IsNull() && !account.IsUnknown() {
				installExperience := graphmodels.NewWinGetAppInstallExperience()
				if err := convert.FrameworkToGraphEnum(account, graphmodels.ParseRunAsAccountType, installExperience.SetRunAsAccount); err != nil {
					return nil, fmt.Errorf("set WinGet install experience run_as_account: %w", err)
				}
				requestBody.SetInstallExperience(installExperience)
			}
		}
	}

	if !data.Description.Equal(prior.Description) {
		convert.FrameworkToGraphString(data.Description, requestBody.SetDescription)
	}
	if !data.Publisher.Equal(prior.Publisher) {
		convert.FrameworkToGraphString(data.Publisher, requestBody.SetPublisher)
	}
	if !data.DisplayName.Equal(prior.DisplayName) {
		convert.FrameworkToGraphString(data.DisplayName, requestBody.SetDisplayName)
	}

	// Graph keeps omitted values on PATCH. Clear removed optional fields with explicit nulls.
	if !data.PrivacyInformationUrl.Equal(prior.PrivacyInformationUrl) {
		if data.PrivacyInformationUrl.IsNull() {
			requestBody.SetPrivacyInformationUrl(nil)
		} else {
			convert.FrameworkToGraphString(data.PrivacyInformationUrl, requestBody.SetPrivacyInformationUrl)
		}
	}
	if !data.InformationUrl.Equal(prior.InformationUrl) {
		if data.InformationUrl.IsNull() {
			requestBody.SetInformationUrl(nil)
		} else {
			convert.FrameworkToGraphString(data.InformationUrl, requestBody.SetInformationUrl)
		}
	}
	if !data.Owner.Equal(prior.Owner) {
		if data.Owner.IsNull() {
			requestBody.SetOwner(nil)
		} else {
			convert.FrameworkToGraphString(data.Owner, requestBody.SetOwner)
		}
	}
	if !data.Developer.Equal(prior.Developer) {
		if data.Developer.IsNull() {
			requestBody.SetDeveloper(nil)
		} else {
			convert.FrameworkToGraphString(data.Developer, requestBody.SetDeveloper)
		}
	}
	if !data.Notes.Equal(prior.Notes) {
		if data.Notes.IsNull() {
			requestBody.SetNotes(nil)
		} else {
			convert.FrameworkToGraphString(data.Notes, requestBody.SetNotes)
		}
	}
	if creating || !data.LargeIcon.Equal(prior.LargeIcon) {
		if err := applyConfiguredIcon(data.LargeIcon, requestBody); err != nil {
			return nil, err
		}
	}

	convert.FrameworkToGraphBool(data.IsFeatured, requestBody.SetIsFeatured)
	convert.FrameworkToGraphString(data.ManifestHash, requestBody.SetManifestHash)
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
