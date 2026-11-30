package feed

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// RenderTemplate implements the subset of the client's template language the
// TUI needs: {{path}} and {{path | filter(arg) | ...}}.
//
// Supported filters: upper, lower, truncate(n), default("x"), json.
func RenderTemplate(source string, payload any) (string, error) {
	var out strings.Builder
	rest := source
	for {
		start := strings.Index(rest, "{{")
		if start < 0 {
			out.WriteString(rest)
			break
		}
		end := strings.Index(rest[start:], "}}")
		if end < 0 {
			return "", fmt.Errorf("unclosed template expression")
		}
		out.WriteString(rest[:start])
		expr := rest[start+2 : start+end]
		value, err := evalExpression(expr, payload)
		if err != nil {
			return "", err
		}
		out.WriteString(value)
		rest = rest[start+end+2:]
	}
	return out.String(), nil
}

func evalExpression(expr string, payload any) (string, error) {
	parts := splitPipes(expr)
	path := strings.TrimSpace(parts[0])
	current := Value(payload, path)
	for _, raw := range parts[1:] {
		name, arg := parseFilter(strings.TrimSpace(raw))
		switch name {
		case "upper":
			current = strings.ToUpper(asText(current))
		case "lower":
			current = strings.ToLower(asText(current))
		case "truncate":
			n, err := strconv.Atoi(arg)
			if err != nil || n < 0 {
				return "", fmt.Errorf("truncate needs a length")
			}
			text := asText(current)
			if len(text) > n {
				text = strings.TrimSpace(text[:n]) + "…"
			}
			current = text
		case "default":
			if strings.TrimSpace(asText(current)) == "" {
				current = strings.Trim(arg, `"`)
			}
		case "json":
			current = asJSON(current)
		default:
			return "", fmt.Errorf("unknown filter %q", name)
		}
	}
	return asText(current), nil
}

func splitPipes(expr string) []string {
	var parts []string
	depth := 0
	inQuote := false
	last := 0
	for i, r := range expr {
		switch r {
		case '"':
			inQuote = !inQuote
		case '(':
			if !inQuote {
				depth++
			}
		case ')':
			if !inQuote && depth > 0 {
				depth--
			}
		case '|':
			if !inQuote && depth == 0 {
				parts = append(parts, expr[last:i])
				last = i + 1
			}
		}
	}
	return append(parts, expr[last:])
}

func parseFilter(raw string) (string, string) {
	open := strings.IndexByte(raw, '(')
	if open < 0 {
		return raw, ""
	}
	closeIdx := strings.LastIndexByte(raw, ')')
	if closeIdx < open {
		return raw, ""
	}
	return strings.TrimSpace(raw[:open]), strings.TrimSpace(raw[open+1 : closeIdx])
}

func asText(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		if v == float64(int64(v)) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, asText(item))
		}
		return strings.Join(parts, ", ")
	default:
		return asJSON(v)
	}
}

func asJSON(value any) string {
	if value == nil {
		return ""
	}
	out, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	return string(out)
}
