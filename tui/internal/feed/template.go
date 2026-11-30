package feed

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// RenderTemplate implements the client's template language: {{path}} and
// {{path | filter(arg) | ...}}. It mirrors the Flutter client's
// TemplateEngine, so one config renders the same in every client.
//
// Filters: date(pattern), timeago, duration, truncate(n), default(x),
// join(sep), upper, lower, json, number(decimals).
//
// Any compile error (unclosed expression, bad path, unknown filter, wrong
// argument count) fails the whole render, and the caller falls back to the
// untemplated message.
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
		value, err := evalExpression(rest[start+2:start+end], payload)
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
	switch {
	case path == "":
		return "", fmt.Errorf("missing field path")
	case !validPath(path):
		return "", fmt.Errorf("invalid field path %q", path)
	}
	current := Value(payload, path)
	for _, raw := range parts[1:] {
		name, argText, err := splitFilter(strings.TrimSpace(raw))
		if err != nil {
			return "", err
		}
		args, err := parseArgs(argText)
		if err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		if err := checkArity(name, len(args)); err != nil {
			return "", err
		}
		current, err = applyFilter(name, args, current)
		if err != nil {
			return "", err
		}
	}
	return asText(current), nil
}

// splitFilter splits "truncate(80)" into its name and raw argument text.
func splitFilter(raw string) (string, string, error) {
	open := strings.IndexByte(raw, '(')
	if open < 0 {
		return raw, "", nil
	}
	if !strings.HasSuffix(raw, ")") {
		return "", "", fmt.Errorf("unclosed filter arguments: %s", raw)
	}
	return strings.TrimSpace(raw[:open]), raw[open+1 : len(raw)-1], nil
}

// parseArgs reads a comma-separated argument list into strings, numbers,
// booleans and nulls, the way the Flutter client does.
func parseArgs(text string) ([]any, error) {
	var args []any
	index := 0
	skip := func() {
		for index < len(text) && (text[index] == ' ' || text[index] == '\t') {
			index++
		}
	}
	for {
		skip()
		if index >= len(text) {
			return args, nil
		}
		if quote := text[index]; quote == '"' || quote == '\'' {
			index++
			var arg strings.Builder
			closed := false
			for index < len(text) {
				char := text[index]
				if char == '\\' && index+1 < len(text) {
					arg.WriteByte(text[index+1])
					index += 2
					continue
				}
				index++
				if char == quote {
					closed = true
					break
				}
				arg.WriteByte(char)
			}
			if !closed {
				return nil, fmt.Errorf("unclosed quoted argument")
			}
			args = append(args, arg.String())
		} else {
			start := index
			for index < len(text) && text[index] != ',' {
				index++
			}
			args = append(args, literalArg(strings.TrimSpace(text[start:index])))
		}
		skip()
		if index >= len(text) {
			return args, nil
		}
		if text[index] != ',' {
			return nil, fmt.Errorf("invalid filter arguments: %s", text)
		}
		index++
	}
}

func literalArg(token string) any {
	switch token {
	case "true":
		return true
	case "false":
		return false
	case "null":
		return nil
	}
	if number, err := strconv.ParseFloat(token, 64); err == nil {
		return number
	}
	return token
}

// checkArity applies the client's argument-count rule per filter.
func checkArity(name string, count int) error {
	minArgs, maxArgs, known := arity(name)
	if !known {
		return fmt.Errorf("unknown filter %q", name)
	}
	if count < minArgs || count > maxArgs {
		return fmt.Errorf("wrong number of arguments for filter %q", name)
	}
	return nil
}

func arity(name string) (int, int, bool) {
	switch name {
	case "date", "join", "number":
		return 0, 1, true
	case "truncate", "default":
		return 1, 1, true
	case "timeago", "duration", "upper", "lower", "json":
		return 0, 0, true
	}
	return 0, 0, false
}

func applyFilter(name string, args []any, value any) (any, error) {
	switch name {
	case "upper":
		return strings.ToUpper(asText(value)), nil
	case "lower":
		return strings.ToLower(asText(value)), nil
	case "truncate":
		limit, ok := argNumber(args[0])
		if !ok || limit < 0 {
			return nil, fmt.Errorf("truncate needs a length")
		}
		text := []rune(asText(value))
		if len(text) <= int(limit) {
			return string(text), nil
		}
		return string(text[:int(limit)]) + "…", nil
	case "default":
		if strings.TrimSpace(asText(value)) == "" {
			return args[0], nil
		}
		return value, nil
	case "json":
		return asJSON(value), nil
	case "join":
		separator := ", "
		if len(args) > 0 {
			separator = asText(args[0])
		}
		items, ok := value.([]any)
		if !ok {
			return asText(value), nil
		}
		parts := make([]string, 0, len(items))
		for _, item := range items {
			parts = append(parts, asText(item))
		}
		return strings.Join(parts, separator), nil
	case "date":
		pattern := "yyyy-MM-dd HH:mm"
		if len(args) > 0 {
			pattern = asText(args[0])
		}
		return formatDate(value, pattern), nil
	case "timeago":
		return timeAgo(value), nil
	case "duration":
		return formatDuration(value), nil
	case "number":
		var decimals *int
		if len(args) > 0 {
			if number, ok := argNumber(args[0]); ok {
				n := int(number)
				decimals = &n
			}
		}
		return formatNumber(value, decimals), nil
	}
	return nil, fmt.Errorf("unknown filter %q", name)
}

func argNumber(arg any) (float64, bool) {
	switch v := arg.(type) {
	case float64:
		return v, true
	case string:
		number, err := strconv.ParseFloat(v, 64)
		return number, err == nil
	}
	return 0, false
}

func formatDate(value any, pattern string) string {
	instant, ok := parseInstant(value)
	if !ok {
		return asText(value)
	}
	local := instant.Local()
	format := func(size int, units int64) string {
		return fmt.Sprintf("%0*d", size, units)
	}
	replacer := strings.NewReplacer(
		"yyyy", format(4, int64(local.Year())),
		"MM", format(2, int64(local.Month())),
		"dd", format(2, int64(local.Day())),
		"HH", format(2, int64(local.Hour())),
		"mm", format(2, int64(local.Minute())),
		"ss", format(2, int64(local.Second())),
		"SSS", format(3, int64(local.Nanosecond()/1e6)),
	)
	return replacer.Replace(pattern)
}

// timeAgo matches the client's wording: just now, 5m ago, 2h ago, 3d ago.
func timeAgo(value any) string {
	instant, ok := parseInstant(value)
	if !ok {
		return asText(value)
	}
	seconds := int(time.Since(instant).Seconds())
	switch {
	case seconds < 60:
		return "just now"
	case seconds < 3600:
		return fmt.Sprintf("%dm ago", seconds/60)
	case seconds < 86400:
		return fmt.Sprintf("%dh ago", seconds/3600)
	default:
		return fmt.Sprintf("%dd ago", seconds/86400)
	}
}

// formatDuration turns milliseconds into 48s, 1m 5s or 1h 2m.
func formatDuration(value any) string {
	millis, ok := numericValue(value)
	if !ok {
		return asText(value)
	}
	total := int64(millis) / 1000
	switch {
	case total < 1:
		return "<1s"
	case total < 60:
		return fmt.Sprintf("%ds", total)
	case total < 3600:
		if seconds := total % 60; seconds != 0 {
			return fmt.Sprintf("%dm %ds", total/60, seconds)
		}
		return fmt.Sprintf("%dm", total/60)
	default:
		if minutes := (total % 3600) / 60; minutes != 0 {
			return fmt.Sprintf("%dh %dm", total/3600, minutes)
		}
		return fmt.Sprintf("%dh", total/3600)
	}
}

func formatNumber(value any, decimals *int) string {
	number, ok := numericValue(value)
	if !ok {
		return asText(value)
	}
	switch {
	case decimals == nil:
		if number == float64(int64(number)) {
			return strconv.FormatInt(int64(number), 10)
		}
		return strconv.FormatFloat(number, 'f', -1, 64)
	case *decimals <= 0:
		return strconv.FormatInt(int64(math.Round(number)), 10)
	default:
		factor := math.Pow(10, float64(*decimals))
		return strconv.FormatFloat(math.Round(number*factor)/factor, 'f', *decimals, 64)
	}
}

func parseInstant(value any) (time.Time, bool) {
	switch v := value.(type) {
	case string:
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"} {
			if instant, err := time.ParseInLocation(layout, v, time.Local); err == nil {
				return instant, true
			}
		}
		if millis, err := strconv.ParseInt(v, 10, 64); err == nil {
			return time.UnixMilli(millis), true
		}
	case float64:
		return time.UnixMilli(int64(v)), true
	}
	return time.Time{}, false
}

func numericValue(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case string:
		number, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return number, err == nil
	}
	return 0, false
}

func splitPipes(expr string) []string {
	var parts []string
	depth := 0
	var quote byte
	last := 0
	for i := 0; i < len(expr); i++ {
		char := expr[i]
		switch {
		case quote != 0:
			switch char {
			case '\\':
				i++
			case quote:
				quote = 0
			}
		case char == '"' || char == '\'':
			quote = char
		case char == '(':
			depth++
		case char == ')':
			if depth > 0 {
				depth--
			}
		case char == '|' && depth == 0:
			parts = append(parts, expr[last:i])
			last = i + 1
		}
	}
	return append(parts, expr[last:])
}

// validPath mirrors the client's path grammar so a typo falls back instead of
// rendering the whole payload.
func validPath(path string) bool {
	for i := 0; i < len(path); {
		switch path[i] {
		case '.':
			i++
		case '[':
			end := strings.IndexByte(path[i:], ']')
			if end < 0 {
				return false
			}
			index, err := strconv.Atoi(strings.TrimSpace(path[i+1 : i+end]))
			if err != nil || index < 0 {
				return false
			}
			i += end + 1
		default:
			start := i
			for i < len(path) && path[i] != '.' && path[i] != '[' {
				i++
			}
			if start == i {
				return false
			}
		}
	}
	return true
}

// asText renders a value the way the client does: strings as-is, numbers and
// booleans as text, objects and arrays as compact JSON.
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
