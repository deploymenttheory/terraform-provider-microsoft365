package graphBetaWindowsUpdatesDeviceEnrollment

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	graphmodels "github.com/microsoftgraph/msgraph-beta-sdk-go/models/windowsupdates"
)

// mapDeviceToModel maps a Windows Updates updatable asset to the Terraform model.
//
// Graph returns enrollment information for every update category, including categories the device is not enrolled in
// (enrollmentState notEnrolled). Only categories the device is enrolled in, or moving into or out of, are mapped.
func mapDeviceToModel(device graphmodels.UpdatableAssetable) EnrolledDevice {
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
		enrolledDevice.Enrollments = appendEnrollment(enrolledDevice.Enrollments, "driver", enrollment.GetDriver())
		enrolledDevice.Enrollments = appendEnrollment(enrolledDevice.Enrollments, "feature", enrollment.GetFeature())
		enrolledDevice.Enrollments = appendEnrollment(enrolledDevice.Enrollments, "quality", enrollment.GetQuality())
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

// appendEnrollment adds the category to enrollments unless Graph reports it as not enrolled.
func appendEnrollment(enrollments []UpdateManagementEnrollment, category string, information graphmodels.UpdateCategoryEnrollmentInformationable) []UpdateManagementEnrollment {
	if information == nil || information.GetEnrollmentState() == nil || *information.GetEnrollmentState() == graphmodels.NOTENROLLED_ENROLLMENTSTATE {
		return enrollments
	}
	return append(enrollments, UpdateManagementEnrollment{UpdateCategory: types.StringValue(category), EnrollmentState: types.StringValue(information.GetEnrollmentState().String())})
}
