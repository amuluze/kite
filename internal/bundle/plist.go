package bundle

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// parsePlistXML parses an XML property list whose root is a <dict> into typed
// Go values: map[string]any, []any, string, int64, float64 and bool. Unsupported
// value types (data, date, ...) are rejected explicitly rather than coerced.
func parsePlistXML(data []byte) (map[string]any, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	var rootStart *xml.StartElement
	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, errors.New("empty plist document")
			}
			return nil, fmt.Errorf("plist XML: %w", err)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			se := t
			rootStart = &se
		}
		if rootStart != nil {
			break
		}
	}
	if rootStart.Name.Local != "plist" {
		return nil, fmt.Errorf("expected <plist> root element, got <%s>", rootStart.Name.Local)
	}
	// Next non-whitespace element inside <plist> must be <dict>.
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("plist body: %w", err)
		}
		switch t := tok.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return nil, errors.New("unexpected text directly inside <plist>")
			}
		case xml.StartElement:
			if t.Name.Local != "dict" {
				return nil, fmt.Errorf("expected top-level <dict> in <plist>, got <%s>", t.Name.Local)
			}
			m, err := decodePlistDict(dec)
			if err != nil {
				return nil, err
			}
			// Require closing </plist> and then only whitespace to EOF.
			closedPlist := false
			for {
				tok2, err2 := dec.Token()
				if errors.Is(err2, io.EOF) {
					break
				}
				if err2 != nil {
					return nil, err2
				}
				switch t2 := tok2.(type) {
				case xml.EndElement:
					if t2.Name.Local == "plist" {
						closedPlist = true
					}
				case xml.CharData:
					if strings.TrimSpace(string(t2)) != "" {
						return nil, errors.New("unexpected trailing characters after plist dict")
					}
				case xml.StartElement:
					return nil, fmt.Errorf("unexpected extra element <%s> in <plist>", t2.Name.Local)
				}
			}
			if !closedPlist {
				return nil, errors.New("missing closing </plist>")
			}
			return m, nil
		}
	}
}

func decodePlistDict(dec *xml.Decoder) (map[string]any, error) {
	out := make(map[string]any)
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("unclosed <dict>: %w", err)
		}
		switch t := tok.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return nil, errors.New("unexpected text inside plist <dict>")
			}
		case xml.EndElement:
			if t.Name.Local != "dict" {
				return nil, fmt.Errorf("unexpected closing </%s> inside <dict>", t.Name.Local)
			}
			return out, nil
		case xml.StartElement:
			if t.Name.Local != "key" {
				return nil, fmt.Errorf("expected <key> in <dict>, got <%s>", t.Name.Local)
			}
			key, err := readPlistText(dec, "key")
			if err != nil {
				return nil, err
			}
			if key == "" {
				return nil, errors.New("plist <key> must not be empty")
			}
			if _, dup := out[key]; dup {
				return nil, fmt.Errorf("duplicate plist key %q", key)
			}
			val, err := decodeNextPlistValue(dec)
			if err != nil {
				return nil, fmt.Errorf("key %q: %w", key, err)
			}
			out[key] = val
		}
	}
}

func decodeNextPlistValue(dec *xml.Decoder) (any, error) {
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(t)) == "" {
				continue
			}
			return nil, errors.New("unexpected text before plist value")
		case xml.StartElement:
			switch t.Name.Local {
			case "string":
				return readPlistText(dec, "string")
			case "integer":
				s, err := readPlistText(dec, "integer")
				if err != nil {
					return nil, err
				}
				n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
				if err != nil {
					return nil, fmt.Errorf("invalid <integer> %q", s)
				}
				return n, nil
			case "real":
				s, err := readPlistText(dec, "real")
				if err != nil {
					return nil, err
				}
				f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
				if err != nil {
					return nil, fmt.Errorf("invalid <real> %q", s)
				}
				return f, nil
			case "true", "false":
				b := t.Name.Local == "true"
				s, err := readPlistText(dec, t.Name.Local)
				if err != nil {
					return nil, err
				}
				if strings.TrimSpace(s) != "" {
					return nil, fmt.Errorf("<%s> must be empty", t.Name.Local)
				}
				return b, nil
			case "array":
				return decodePlistArray(dec)
			case "dict":
				return decodePlistDict(dec)
			default:
				return nil, fmt.Errorf("unsupported plist value element <%s>", t.Name.Local)
			}
		default:
			return nil, errors.New("expected plist value element")
		}
	}
}

func decodePlistArray(dec *xml.Decoder) ([]any, error) {
	out := make([]any, 0)
	for {
		tok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("unclosed <array>: %w", err)
		}
		switch t := tok.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(t)) != "" {
				return nil, errors.New("unexpected text inside plist <array>")
			}
		case xml.EndElement:
			if t.Name.Local != "array" {
				return nil, fmt.Errorf("unexpected closing </%s> inside <array>", t.Name.Local)
			}
			return out, nil
		default:
			// Reuse single-value decoding by wrapping the already consumed start tag.
			se, ok := tok.(xml.StartElement)
			if !ok {
				return nil, errors.New("unexpected token inside <array>")
			}
			v, err := decodePlistValueFromStart(dec, se)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
	}
}

func decodePlistValueFromStart(dec *xml.Decoder, se xml.StartElement) (any, error) {
	switch se.Name.Local {
	case "string":
		return readPlistText(dec, "string")
	case "integer":
		s, err := readPlistText(dec, "integer")
		if err != nil {
			return nil, err
		}
		return strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	case "real":
		s, err := readPlistText(dec, "real")
		if err != nil {
			return nil, err
		}
		return strconv.ParseFloat(strings.TrimSpace(s), 64)
	case "true", "false":
		s, err := readPlistText(dec, se.Name.Local)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(s) != "" {
			return nil, fmt.Errorf("<%s> must be empty", se.Name.Local)
		}
		return se.Name.Local == "true", nil
	case "array":
		return decodePlistArray(dec)
	case "dict":
		return decodePlistDict(dec)
	default:
		return nil, fmt.Errorf("unsupported plist value element <%s>", se.Name.Local)
	}
}

func readPlistText(dec *xml.Decoder, tag string) (string, error) {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", fmt.Errorf("reading <%s>: %w", tag, err)
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.WriteString(string(t))
		case xml.StartElement:
			return "", fmt.Errorf("nested element <%s> inside <%s> is not allowed", t.Name.Local, tag)
		case xml.EndElement:
			if t.Name.Local == tag {
				return b.String(), nil
			}
		}
	}
}

func marshalPlistXML(m map[string]any) string {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString("<!DOCTYPE plist PUBLIC \"-//Apple//DTD PLIST 1.0//EN\" \"http://www.apple.com/DTDs/PropertyList-1.0.dtd\">\n")
	b.WriteString("<plist version=\"1.0\">\n")
	writePlistDict(&b, m, "")
	b.WriteString("\n</plist>\n")
	return b.String()
}

func writePlistDict(b *strings.Builder, m map[string]any, indent string) {
	b.WriteString(indent + "<dict>")
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	childIndent := indent + "  "
	for _, k := range keys {
		b.WriteString("\n" + childIndent + "<key>" + escapeXML(k) + "</key>\n")
		writePlistValue(b, m[k], childIndent)
	}
	b.WriteString("\n" + indent + "</dict>")
}

func writePlistValue(b *strings.Builder, v any, indent string) {
	switch x := v.(type) {
	case string:
		b.WriteString(indent + "<string>" + escapeXML(x) + "</string>")
	case bool:
		if x {
			b.WriteString(indent + "<true/>")
		} else {
			b.WriteString(indent + "<false/>")
		}
	case int64:
		b.WriteString(indent + "<integer>" + strconv.FormatInt(x, 10) + "</integer>")
	case int:
		b.WriteString(indent + "<integer>" + strconv.Itoa(x) + "</integer>")
	case float64:
		b.WriteString(indent + "<real>" + strconv.FormatFloat(x, 'g', -1, 64) + "</real>")
	case []any:
		b.WriteString(indent + "<array>")
		for _, item := range x {
			b.WriteString("\n")
			writePlistValue(b, item, indent+"  ")
		}
		if len(x) > 0 {
			b.WriteString("\n" + indent)
		}
		b.WriteString("</array>")
	case map[string]any:
		writePlistDict(b, x, indent)
	default:
		// Inputs are validated by parsePlistXML/parseDocumentTypes/merge; encode
		// a safe string fallback rather than emitting invalid XML tags.
		b.WriteString(indent + "<string>" + escapeXML(fmt.Sprint(x)) + "</string>")
	}
}

// parseDocumentTypes converts the -document-types inline JSON array or JSON
// file into a non-empty []any of CFBundleDocumentTypes dictionaries.
func parseDocumentTypes(raw, baseDir string) ([]any, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil, nil
	}
	if !strings.HasPrefix(s, "[") {
		p := s
		if !filepath.IsAbs(p) {
			p = filepath.Join(baseDir, p)
		}
		st, err := os.Stat(p)
		if err != nil {
			return nil, fmt.Errorf("document-types file: %w", err)
		}
		if !st.Mode().IsRegular() {
			return nil, fmt.Errorf("document-types path %q is not a regular file", p)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		s = string(data)
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var top any
	if err := dec.Decode(&top); err != nil {
		return nil, fmt.Errorf("document-types JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return nil, errors.New("document-types JSON must contain a single array value")
	}
	arr, ok := top.([]any)
	if !ok || len(arr) == 0 {
		return nil, errors.New("document-types must be a non-empty JSON array of objects")
	}
	out := make([]any, len(arr))
	for i, item := range arr {
		if _, isObj := item.(map[string]any); !isObj {
			return nil, fmt.Errorf("document-types[%d] must be a JSON object", i)
		}
		v, err := jsonValueToPlist(item)
		if err != nil {
			return nil, fmt.Errorf("document-types[%d]: %w", i, err)
		}
		out[i] = v
	}
	return out, nil
}

func jsonValueToPlist(v any) (any, error) {
	switch x := v.(type) {
	case string, bool:
		return x, nil
	case json.Number:
		s := x.String()
		if strings.ContainsAny(s, ".eE") {
			f, err := x.Float64()
			if err != nil {
				return nil, err
			}
			return f, nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, err
		}
		return n, nil
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			pv, err := jsonValueToPlist(item)
			if err != nil {
				return nil, err
			}
			out[i] = pv
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, item := range x {
			pv, err := jsonValueToPlist(item)
			if err != nil {
				return nil, fmt.Errorf("field %q: %w", k, err)
			}
			out[k] = pv
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported JSON value %v (null is not supported in plists)", v)
	}
}
