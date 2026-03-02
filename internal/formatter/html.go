package formatter

import (
	"bytes"
	"html/template"
)

type HTMLFormatter struct{}

func (f *HTMLFormatter) Format(data map[string]interface{}) ([]byte, error) {
	const tpl = `<html><body><table border="1">
{{ range $key, $value := . }}<tr><td>{{ $key }}</td><td>{{ $value }}</td></tr>{{ end }}
</table></body></html>`
	tmpl, err := template.New("html").Parse(tpl)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (f *HTMLFormatter) ContentType() string {
	return "text/html; charset=utf-8"
}
