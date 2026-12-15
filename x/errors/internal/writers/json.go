package writers

import (
	"encoding/json"
	"maps"
)

func (e *ErrorImpl) MarshalJSON() ([]byte, error) {
	values := map[string]any{}

	maps.Copy(values, e.Details())
	values["kind"] = e.Type()
	if code, ok := e.GetCode(); ok {
		values["code"] = code
	}
	values["message"] = e.Error()

	return json.Marshal(values)
}
