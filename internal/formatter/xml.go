package formatter

import "encoding/xml"

type XMLFormatter struct{}

func (f *XMLFormatter) Format(data map[string]interface{}) ([]byte, error) {
	type item struct {
		Key   string      `xml:"key"`
		Value interface{} `xml:"value"`
	}
	type response struct {
		XMLName xml.Name `xml:"response"`
		Items   []item   `xml:"item"`
	}
	items := make([]item, 0, len(data))
	for k, v := range data {
		items = append(items, item{Key: k, Value: v})
	}
	return xml.Marshal(response{Items: items})
}

func (f *XMLFormatter) ContentType() string {
	return "application/xml"
}
