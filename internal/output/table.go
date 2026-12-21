package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"text/tabwriter"
)

type TableFormatter struct{}

func (f *TableFormatter) Format(w io.Writer, data interface{}, columns []Column) error {
	rows, err := toRows(data, columns)
	if err != nil {
		return err
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	// Header
	headers := make([]string, len(columns))
	for i, col := range columns {
		headers[i] = col.Header
	}
	fmt.Fprintln(tw, strings.Join(headers, "\t"))

	// Rows
	for _, row := range rows {
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	}

	return tw.Flush()
}

func toRows(data interface{}, columns []Column) ([][]string, error) {
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}

	var items []map[string]interface{}
	if err := decodeNumbers(raw, &items); err != nil {
		var item map[string]interface{}
		if err := decodeNumbers(raw, &item); err != nil {
			return nil, fmt.Errorf("data must be a JSON object or array")
		}
		items = []map[string]interface{}{item}
	}

	rows := make([][]string, 0, len(items))
	for _, item := range items {
		row := make([]string, len(columns))
		for i, col := range columns {
			val, ok := item[col.Field]
			if !ok {
				row[i] = ""
				continue
			}
			row[i] = formatValue(val)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func formatValue(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case json.Number:
		if _, err := val.Int64(); err == nil {
			return val.String()
		}
		f, err := val.Float64()
		if err != nil {
			return val.String()
		}
		return formatValue(f)
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		return fmt.Sprintf("%g", val)
	default:
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Slice, reflect.Map:
			// An Encoder can leave &, < and > as they are; json.Marshal escapes them.
			var b bytes.Buffer
			enc := json.NewEncoder(&b)
			enc.SetEscapeHTML(false)
			_ = enc.Encode(v)
			return strings.TrimSuffix(b.String(), "\n")
		default:
			return fmt.Sprintf("%v", v)
		}
	}
}

// decodeNumbers decodes JSON like json.Unmarshal but keeps numbers as
// json.Number, so integers above 2^53 print as the API returned them.
func decodeNumbers(raw []byte, v interface{}) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return dec.Decode(v)
}
