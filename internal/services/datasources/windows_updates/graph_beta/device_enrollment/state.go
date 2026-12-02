package graphBetaWindowsUpdatesDeviceEnrollment

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models/windowsupdates"
)

// MapRemoteStateToTerraform maps a Windows Updates updatable asset to the Terraform model.
//
// Graph returns enrollment information for every update category, including categories the device is not enrolled in
// (enrollmentState notEnrolled). Only categories the device is enrolled in, or moving into or out of, are mapped.
func MapRemoteStateToTerraform(device graphmodels.UpdatableAssetable) EnrolledDevice {
	enrolledDevice := EnrolledDevice{
		ID:          types.StringValue(*device.GetId()),
		Enrollments: []UpdateManagementEnrollment{},
		Errors:      []UpdatableAssetError{},
	}

	azureADDevice, ok := device.(graphmodels.AzureADDeviceable)
	if !ok {
		return enrolledDevice
	}

	if enrollment := azureADDevice.GetEnrollment(); enrollment != nil {
		categories := []struct {
			name        string
			information graphmodels.UpdateCategoryEnrollmentInformationable
		}{{"driver", enrollment.GetDriver()}, {"feature", enrollment.GetFeature()}, {"quality", enrollment.GetQuality()}}

		for _, category := range categories {
			if category.information == nil || category.information.GetEnrollmentState() == nil {
				continue
			}
			state := *category.information.GetEnrollmentState()
			if state == graphmodels.NOTENROLLED_ENROLLMENTSTATE {
				continue
			}
			enrolledDevice.Enrollments = append(enrolledDevice.Enrollments, UpdateManagementEnrollment{
				UpdateCategory:  types.StringValue(category.name),
				EnrollmentState: types.StringValue(state.String()),
			})
		}
	}

	for _, deviceError := range azureADDevice.GetErrors() {
		if _, ok := deviceError.(graphmodels.AzureADDeviceRegistrationErrorable); ok {
			enrolledDevice.Errors = append(enrolledDevice.Errors, UpdatableAssetError{
				ErrorCode:    types.StringValue("AzureADDeviceRegistrationError"),
				ErrorMessage: types.StringValue("Device registration error occurred"),
			})
		}
	}

	return enrolledDevice
}
