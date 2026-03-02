package formatter

import "encoding/json"

type JSONFormatter struct{}

func (f *JSONFormatter) Format(data map[string]interface{}) ([]byte, error) {
	return json.Marshal(data)
}

func (f *JSONFormatter) ContentType() string {
	return "application/json"
}
