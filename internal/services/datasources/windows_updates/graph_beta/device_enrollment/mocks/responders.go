package mocks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jarcoal/httpmock"
)

// azureADDeviceFilter is the filter the data source sends to keep updatable asset groups out of list results.
const azureADDeviceFilter = "isof('microsoft.graph.windowsUpdates.azureADDevice')"

// RegisterGetDeviceByIdSuccessMock registers a mock for successful device lookup by ID
func RegisterGetDeviceByIdSuccessMock() {
	registerGetDeviceByIdResponder()
}

func registerGetDeviceByIdResponder() {
	responseFile := getResponseFilePath("get_device_by_id_success.json")
	responseData, err := os.ReadFile(responseFile)
	if err != nil {
		panic("Failed to load mock response file: " + err.Error())
	}

	var responseObj map[string]interface{}
	if err := json.Unmarshal(responseData, &responseObj); err != nil {
		panic("Failed to parse mock response JSON: " + err.Error())
	}

	httpmock.RegisterResponder("GET", `=~^https://graph\.microsoft\.com/beta/admin/windows/updates/updatableAssets/[0-9a-fA-F-]+$`, func(req *http.Request) (*http.Response, error) {
		resp, err := httpmock.NewJsonResponse(200, responseObj)
		if err != nil {
			return httpmock.NewStringResponse(500, ""), nil
		}
		return resp, nil
	})
}

// RegisterListAllDevicesSuccessMock registers a mock for successful list all devices
func RegisterListAllDevicesSuccessMock() {
	registerListAllDevicesResponder()
}

func registerListAllDevicesResponder() {
	responseFile := getResponseFilePath("list_all_devices_success.json")
	responseData, err := os.ReadFile(responseFile)
	if err != nil {
		panic("Failed to load mock response file: " + err.Error())
	}

	var responseObj map[string]interface{}
	if err := json.Unmarshal(responseData, &responseObj); err != nil {
		panic("Failed to parse mock response JSON: " + err.Error())
	}

	httpmock.RegisterResponder("GET", `=~^https://graph\.microsoft\.com/beta/admin/windows/updates/updatableAssets`, func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("$filter") != azureADDeviceFilter {
			return httpmock.NewStringResponse(400, `{"error":{"code":"BadRequest","message":"expected the azureADDevice filter"}}`), nil
		}
		resp, err := httpmock.NewJsonResponse(200, responseObj)
		if err != nil {
			return httpmock.NewStringResponse(500, ""), nil
		}
		return resp, nil
	})
}

// RegisterListDevicesWithFilterSuccessMock registers a mock for list devices with OData filter
func RegisterListDevicesWithFilterSuccessMock() {
	registerListDevicesWithFilterResponder()
}

func registerListDevicesWithFilterResponder() {
	responseFile := getResponseFilePath("list_devices_with_filter_success.json")
	responseData, err := os.ReadFile(responseFile)
	if err != nil {
		panic("Failed to load mock response file: " + err.Error())
	}

	var responseObj map[string]interface{}
	if err := json.Unmarshal(responseData, &responseObj); err != nil {
		panic("Failed to parse mock response JSON: " + err.Error())
	}

	httpmock.RegisterResponder("GET", `=~^https://graph\.microsoft\.com/beta/admin/windows/updates/updatableAssets\?.*filter=`, func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("$filter") != azureADDeviceFilter+" and (id eq 'fb95f07d-9e73-411d-99ab-7eca3a5122b1')" {
			return httpmock.NewStringResponse(400, `{"error":{"code":"BadRequest","message":"expected the azureADDevice filter combined with the custom filter"}}`), nil
		}
		resp, err := httpmock.NewJsonResponse(200, responseObj)
		if err != nil {
			return httpmock.NewStringResponse(500, ""), nil
		}
		return resp, nil
	})
}

// RegisterGetDeviceByIdErrorMock registers a mock for device not found error
func RegisterGetDeviceByIdErrorMock() {
	registerGetDeviceByIdErrorResponder()
}

func registerGetDeviceByIdErrorResponder() {
	httpmock.RegisterResponder("GET", `=~^https://graph\.microsoft\.com/beta/admin/windows/updates/updatableAssets/[0-9a-fA-F-]+$`, func(req *http.Request) (*http.Response, error) {
		errorResponse := map[string]interface{}{
			"error": map[string]interface{}{
				"code":    "NotFound",
				"message": "Device not found",
			},
		}
		resp, err := httpmock.NewJsonResponse(404, errorResponse)
		if err != nil {
			return httpmock.NewStringResponse(500, ""), nil
		}
		return resp, nil
	})
}

// RegisterGetDeviceWithRegistrationErrorMock registers a mock for device with registration errors
func RegisterGetDeviceWithRegistrationErrorMock() {
	registerGetDeviceWithRegistrationErrorResponder()
}

func registerGetDeviceWithRegistrationErrorResponder() {
	responseFile := getResponseFilePath("get_device_with_error_success.json")
	responseData, err := os.ReadFile(responseFile)
	if err != nil {
		panic("Failed to load mock response file: " + err.Error())
	}

	var responseObj map[string]interface{}
	if err := json.Unmarshal(responseData, &responseObj); err != nil {
		panic("Failed to parse mock response JSON: " + err.Error())
	}

	httpmock.RegisterResponder("GET", `=~^https://graph\.microsoft\.com/beta/admin/windows/updates/updatableAssets/[0-9a-fA-F-]+$`, func(req *http.Request) (*http.Response, error) {
		resp, err := httpmock.NewJsonResponse(200, responseObj)
		if err != nil {
			return httpmock.NewStringResponse(500, ""), nil
		}
		return resp, nil
	})
}

// RegisterGetDeviceByNameSuccessMock registers mocks for device name lookup (Entra devices + enrollment)
func RegisterGetDeviceByNameSuccessMock() {
	registerEntraDevicesByNameResponder([]string{"fb95f07d-9e73-411d-99ab-7eca3a5122b1"})
	registerGetDeviceByIdResponder()
}

// RegisterGetDeviceByAmbiguousNameMock registers an Entra device lookup that returns two devices with the same name
func RegisterGetDeviceByAmbiguousNameMock() {
	registerEntraDevicesByNameResponder([]string{"fb95f07d-9e73-411d-99ab-7eca3a5122b1", "0489a07d-c99c-4362-9d97-ab3230406808"})
	registerGetDeviceByIdResponder()
}

// registerEntraDevicesByNameResponder answers GET /devices filtered by displayName eq 'TEST-DEVICE-001' and rejects any other filter
func registerEntraDevicesByNameResponder(deviceIds []string) {
	httpmock.RegisterResponder("GET", `=~^https://graph\.microsoft\.com/beta/devices`, func(req *http.Request) (*http.Response, error) {
		if req.URL.Query().Get("$filter") != "displayName eq 'TEST-DEVICE-001'" {
			return httpmock.NewStringResponse(400, `{"error":{"code":"BadRequest","message":"unexpected filter"}}`), nil
		}
		value := make([]map[string]any, 0, len(deviceIds))
		for i, deviceId := range deviceIds {
			value = append(value, map[string]any{"id": fmt.Sprintf("entra-object-id-%03d", i+1), "deviceId": deviceId, "displayName": "TEST-DEVICE-001"})
		}
		return httpmock.NewJsonResponse(200, map[string]any{"@odata.context": "https://graph.microsoft.com/beta/$metadata#devices(id,deviceId,displayName)", "value": value})
	})
}

// getResponseFilePath returns the absolute path to a response file
func getResponseFilePath(filename string) string {
	_, currentFile, _, _ := runtime.Caller(0)
	mockDir := filepath.Dir(currentFile)
	return filepath.Join(mockDir, "..", "tests", "responses", "validate_get", filename)
}
