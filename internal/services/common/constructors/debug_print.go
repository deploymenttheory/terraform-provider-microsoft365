package constructors

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/microsoft/kiota-abstractions-go/serialization"
	"github.com/microsoft/kiota-abstractions-go/store"
	jsonserialization "github.com/microsoft/kiota-serialization-json-go"
)

// DebugLogGraphObject is a helper function to serialize and debug log Microsoft Graph objects that
// implement serialization.Parsable.
// This function takes a Microsoft Graph object (like a policy, device configuration, etc.) and converts it
// into a human-readable JSON format before it gets sent to Microsoft's API. It's like taking a snapshot of
// what we're about to send.
//
// Parameters:
//   - ctx: The context for logging
//   - message: A descriptive message that will prefix the JSON in the logs
//   - object: Any Microsoft Graph object that implements serialization.Parsable
//
// Returns:
//   - error: Any error encountered during serialization or logging
//
// Usage example:
//
//	if err := debugLogGraphObject(ctx, "Final JSON to be sent to Graph API", profile); err != nil {
//	    tflog.Error(ctx, "Failed to debug log object", map[string]any{
//	        "error": err.Error(),
//	    })
//	}
func DebugLogGraphObject(ctx context.Context, message string, object serialization.Parsable) error {
	// Match the request adapter's changed-value and explicit-null behavior,
	// while preserving the model's dirty state for the actual request.
	type backingStoreState struct {
		backingStore store.BackingStore
		changedOnly  bool
	}
	var states []backingStoreState
	defer func() {
		for i := len(states) - 1; i >= 0; i-- {
			states[i].backingStore.SetReturnOnlyChangedValues(states[i].changedOnly)
		}
	}()
	factory := serialization.NewSerializationWriterProxyFactory(
		jsonserialization.NewJsonSerializationWriterFactory(),
		func(value serialization.Parsable) error {
			if backed, ok := value.(store.BackedModel); ok && backed.GetBackingStore() != nil {
				backing := backed.GetBackingStore()
				states = append(states, backingStoreState{backing, backing.GetReturnOnlyChangedValues()})
				backing.SetReturnOnlyChangedValues(true)
			}
			return nil
		},
		func(value serialization.Parsable) error {
			if backed, ok := value.(store.BackedModel); ok && backed.GetBackingStore() != nil {
				last := len(states) - 1
				states[last].backingStore.SetReturnOnlyChangedValues(states[last].changedOnly)
				states = states[:last]
			}
			return nil
		},
		func(value serialization.Parsable, writer serialization.SerializationWriter) error {
			if backed, ok := value.(store.BackedModel); ok && backed.GetBackingStore() != nil {
				for _, key := range backed.GetBackingStore().EnumerateKeysForValuesChangedToNil() {
					if err := writer.WriteNullValue(key); err != nil {
						return fmt.Errorf("serialize tracked null %q for Graph debug log: %w", key, err)
					}
				}
			}
			return nil
		},
	)
	writer, err := factory.GetSerializationWriter("application/json")
	if err != nil {
		return err
	}

	defer writer.Close()

	err = writer.WriteObjectValue("", object)
	if err != nil {
		return err
	}

	jsonBytes, err := writer.GetSerializedContent()
	if err != nil {
		return err
	}

	var rawJSON any
	if err := json.Unmarshal(jsonBytes, &rawJSON); err != nil {
		return err
	}

	debugJSON, err := json.MarshalIndent(rawJSON, "", "    ")
	if err != nil {
		return err
	}

	tflog.Debug(ctx, message, map[string]any{
		"json": "\n" + string(debugJSON),
	})

	return nil
}
