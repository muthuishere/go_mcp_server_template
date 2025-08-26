package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

func JsonStringify(value interface{}) string {
	bytes, err := json.Marshal(value)
	if err != nil {
		fmt.Printf("[WARN] failed to marshal value to JSON string: %v\n", err)
		return ""
	}
	return string(bytes)
}

// toJson is a helper to marshal to JSON string

func ConvertJsonStringToMap(jsonString string) (map[string]interface{}, error) {
	// 1. Create a variable of the target type that we want to unmarshal into.
	//    In this case, it's a map where keys are strings and values can be anything.
	var resultMap map[string]interface{}

	// 2. Call json.Unmarshal. It expects a byte slice, so we convert the string.
	//    The second argument must be a pointer to our destination variable.
	err := json.Unmarshal([]byte(jsonString), &resultMap)
	if err != nil {
		// If an error occurred (e.g., the string is not valid JSON),
		// we return nil for the map and the error itself.
		// We wrap the error to provide more context.
		return nil, fmt.Errorf("failed to unmarshal JSON string: %w", err)
	}

	// 3. If everything was successful, the resultMap is now populated.
	//    We return it along with a nil error to signal success.
	return resultMap, nil
}

// GetStringField safely extracts a string value from a map[string]interface{}.
// It returns the string and a boolean 'true' if successful.
// It returns an empty string and 'false' if the key doesn't exist or the value is not a string.
func GetStringField(data map[string]interface{}, key string) string {
	// 1. Check if the key exists in the map.
	value, ok := data[key]
	if !ok {
		return ""
	}

	// 2. Check if the value for that key is a string (type assertion).
	stringValue, ok := value.(string)
	if !ok {
		return ""
	}

	// 3. Success! Return the string value.
	return stringValue
}

func GetStringFieldSafe(data map[string]interface{}, field, defaultValue string) string {
	if value, ok := data[field]; ok {
		if strValue, ok := value.(string); ok {
			return strValue
		}
	}
	return defaultValue
}

// Suggest placing this in utils package, or at the top of your file for now
func GetAsString(m map[string]interface{}, field string) string {
	val, ok := m[field]
	if !ok || val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case []interface{}:
		var parts []string
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, "; ")
	default:
		return fmt.Sprintf("%v", v)
	}
}

// OpenOrCreateFile opens a file for writing, creating it if it doesn't exist
func OpenOrCreateFile(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
}

// OpenFile opens a file for reading
func OpenFile(path string) (*os.File, error) {
	return os.Open(path)
}

// EncodeJSONToWriter encodes v as JSON and writes to w
func EncodeJSONToWriter(w io.Writer, v interface{}) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(v)
}

// DecodeJSONFromReader decodes JSON from r into v
func DecodeJSONFromReader(r io.Reader, v interface{}) error {
	decoder := json.NewDecoder(r)
	return decoder.Decode(v)
}
