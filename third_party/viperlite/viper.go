package viper

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type Viper struct {
	configFile string
	settings   map[string]interface{}
}

func New() *Viper {
	return &Viper{settings: map[string]interface{}{}}
}

func (v *Viper) SetConfigFile(path string) {
	v.configFile = path
}

func (v *Viper) ReadInConfig() error {
	file, err := os.Open(filepath.Clean(v.configFile))
	if err != nil {
		return err
	}
	defer file.Close()

	parsed, err := parseSimpleTOML(file)
	if err != nil {
		return err
	}

	v.settings = parsed
	return nil
}

func (v *Viper) GetStringSlice(key string) []string {
	value, ok := v.lookup(key).([]interface{})
	if ok {
		ret := make([]string, 0, len(value))
		for _, item := range value {
			if s, ok := item.(string); ok {
				ret = append(ret, s)
			}
		}
		return ret
	}

	if value, ok := v.lookup(key).([]string); ok {
		return append([]string(nil), value...)
	}

	return []string{}
}

func (v *Viper) GetString(key string) string {
	switch value := v.lookup(key).(type) {
	case string:
		return value
	case fmt.Stringer:
		return value.String()
	case int:
		return strconv.Itoa(value)
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(value)
	default:
		return ""
	}
}

func (v *Viper) GetBool(key string) bool {
	switch value := v.lookup(key).(type) {
	case bool:
		return value
	case string:
		parsed, _ := strconv.ParseBool(value)
		return parsed
	default:
		return false
	}
}

func (v *Viper) GetInt(key string) int {
	switch value := v.lookup(key).(type) {
	case int:
		return value
	case int64:
		return int(value)
	case float64:
		return int(value)
	case string:
		parsed, _ := strconv.Atoi(value)
		return parsed
	default:
		return 0
	}
}

func (v *Viper) GetStringMap(key string) map[string]interface{} {
	if key == "" {
		return cloneMap(v.settings)
	}

	if value, ok := v.lookup(key).(map[string]interface{}); ok {
		return cloneMap(value)
	}
	return nil
}

func (v *Viper) InConfig(key string) bool {
	return v.lookup(key) != nil
}

func (v *Viper) AllSettings() map[string]interface{} {
	return cloneMap(v.settings)
}

func (v *Viper) MergeConfigMap(settings map[string]interface{}) error {
	mergeMaps(v.settings, settings)
	return nil
}

func (v *Viper) lookup(key string) interface{} {
	if key == "" {
		return v.settings
	}

	current := interface{}(v.settings)
	for _, part := range strings.Split(key, ".") {
		mapping, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}
		current, ok = mapping[part]
		if !ok {
			return nil
		}
	}
	return current
}

func parseSimpleTOML(file *os.File) (map[string]interface{}, error) {
	settings := map[string]interface{}{}
	currentPath := []string{}
	scanner := bufio.NewScanner(file)

	for lineNo := 1; scanner.Scan(); lineNo++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = stripInlineComment(line)
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section := strings.TrimSpace(line[1 : len(line)-1])
			if section == "" {
				return nil, fmt.Errorf("empty section at line %d", lineNo)
			}
			currentPath = strings.Split(section, ".")
			ensureSection(settings, currentPath)
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid assignment at line %d", lineNo)
		}

		key := strings.TrimSpace(parts[0])
		valueText := strings.TrimSpace(parts[1])
		value, err := parseValue(valueText)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}

		assignValue(settings, append(append([]string{}, currentPath...), key), value)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return settings, nil
}

func stripInlineComment(line string) string {
	inQuotes := false
	for i, r := range line {
		switch r {
		case '"':
			inQuotes = !inQuotes
		case '#':
			if !inQuotes {
				return strings.TrimSpace(line[:i])
			}
		}
	}
	return strings.TrimSpace(line)
}

func parseValue(raw string) (interface{}, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, "]") {
		content := strings.TrimSpace(raw[1 : len(raw)-1])
		if content == "" {
			return []interface{}{}, nil
		}
		parts := splitCSV(content)
		ret := make([]interface{}, 0, len(parts))
		for _, part := range parts {
			value, err := parseValue(part)
			if err != nil {
				return nil, err
			}
			ret = append(ret, value)
		}
		return ret, nil
	}
	if strings.HasPrefix(raw, "\"") && strings.HasSuffix(raw, "\"") {
		return strings.Trim(raw, "\""), nil
	}
	if raw == "true" || raw == "false" {
		return raw == "true", nil
	}
	if strings.Contains(raw, ".") {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil {
			return parsed, nil
		}
	}
	if parsed, err := strconv.Atoi(raw); err == nil {
		return parsed, nil
	}
	return raw, nil
}

func splitCSV(input string) []string {
	parts := []string{}
	start := 0
	inQuotes := false
	for i, r := range input {
		switch r {
		case '"':
			inQuotes = !inQuotes
		case ',':
			if !inQuotes {
				parts = append(parts, strings.TrimSpace(input[start:i]))
				start = i + 1
			}
		}
	}
	parts = append(parts, strings.TrimSpace(input[start:]))
	return parts
}

func ensureSection(settings map[string]interface{}, path []string) {
	current := settings
	for _, part := range path {
		next, ok := current[part].(map[string]interface{})
		if !ok {
			next = map[string]interface{}{}
			current[part] = next
		}
		current = next
	}
}

func assignValue(settings map[string]interface{}, path []string, value interface{}) {
	current := settings
	for _, part := range path[:len(path)-1] {
		next, ok := current[part].(map[string]interface{})
		if !ok {
			next = map[string]interface{}{}
			current[part] = next
		}
		current = next
	}
	current[path[len(path)-1]] = value
}

func mergeMaps(dst, src map[string]interface{}) {
	for key, value := range src {
		srcMap, srcIsMap := value.(map[string]interface{})
		dstMap, dstIsMap := dst[key].(map[string]interface{})
		if srcIsMap && dstIsMap {
			mergeMaps(dstMap, srcMap)
			continue
		}
		dst[key] = cloneValue(value)
	}
}

func cloneMap(input map[string]interface{}) map[string]interface{} {
	if input == nil {
		return nil
	}
	ret := make(map[string]interface{}, len(input))
	for key, value := range input {
		ret[key] = cloneValue(value)
	}
	return ret
}

func cloneValue(value interface{}) interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		return cloneMap(typed)
	case []interface{}:
		ret := make([]interface{}, len(typed))
		for i, item := range typed {
			ret[i] = cloneValue(item)
		}
		return ret
	case []string:
		return append([]string(nil), typed...)
	default:
		return typed
	}
}
