package main

import (
	"encoding/json"
	"fmt"
	"github.com/ntiGideon/ui"
	"html/template"
	"io/fs"
	"path/filepath"
	"strings"
	"time"
)

func newTemplateCache() (map[string]*template.Template, error) {
	cache := map[string]*template.Template{}

	// Regular pages
	pages, err := fs.Glob(ui.Files, "html/pages/*.gohtml")
	if err != nil {
		return nil, err
	}

	// CV templates
	cvTemplates, err := fs.Glob(ui.Files, "html/cv-templates/*.gohtml")
	if err != nil {
		return nil, err
	}

	// Process regular pages
	for _, page := range pages {
		name := filepath.Base(page)

		patterns := []string{
			"html/base.gohtml",
			"html/partials/*.gohtml",
			page,
		}

		ts, err := template.New(name).Funcs(functions).ParseFS(ui.Files, patterns...)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	// Process CV templates
	for _, templateFile := range cvTemplates {
		name := filepath.Base(templateFile)

		patterns := []string{
			"html/base.gohtml",
			"html/partials/*.gohtml",
			"html/cv-templates/partials/*.gohtml",
			templateFile,
		}

		ts, err := template.New(name).Funcs(functions).ParseFS(ui.Files, patterns...)
		if err != nil {
			return nil, err
		}

		cache[name] = ts
	}

	return cache, nil
}

var functions = template.FuncMap{
	"formatBytes":        formatBytes,
	"formatDate":         formatDate,
	"formatDateTime":     formatDateTime,
	"formatRelativeTime": formatRelativeTime,
	"truncate":           truncate,
	"add":                add,
	"subtract":           subtract,
	"multiply":           multiply,
	"divide":             divide,
	"mod":                mod,
	"eq":                 eq,
	"ne":                 ne,
	"gt":                 gt,
	"ge":                 ge,
	"lt":                 lt,
	"le":                 le,
	"and":                and,
	"or":                 or,
	"not":                not,
	"default":            defaultVal,
	"safeHTML":           safeHTML,
	"toLower":            strings.ToLower,
	"toUpper":            strings.ToUpper,
	"title":              strings.Title,
	"trim":               strings.TrimSpace,
	"replace":            replace,
	"split":              split,
	"join":               join,
	"contains":           strings.Contains,
	"hasPrefix":          strings.HasPrefix,
	"hasSuffix":          strings.HasSuffix,
	"dict":               dict,
	"slice":              slice,
	"pluck":              pluck,
	"uniq":               uniq,
	"first":              first,
	"last":               last,
	"reverse":            reverse,
	"sort":               sort,
	"where":              where,
	"json":               toJSON,
	"prettyJSON":         prettyJSON,
}

// formatBytes converts bytes to human readable format
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// formatDate formats a time.Time to a readable date
func formatDate(t time.Time) string {
	if t.IsZero() {
		return "Never"
	}
	return t.Format("Jan 2, 2006")
}

// formatDateTime formats a time.Time to a readable date and time
func formatDateTime(t time.Time) string {
	if t.IsZero() {
		return "Never"
	}
	return t.Format("Jan 2, 2006 at 3:04 PM")
}

// formatRelativeTime shows relative time (e.g., "2 hours ago")
func formatRelativeTime(t time.Time) string {
	if t.IsZero() {
		return "Never"
	}

	now := time.Now()
	diff := now.Sub(t)

	if diff < time.Minute {
		return "Just now"
	} else if diff < time.Hour {
		minutes := int(diff.Minutes())
		if minutes == 1 {
			return "1 minute ago"
		}
		return fmt.Sprintf("%d minutes ago", minutes)
	} else if diff < 24*time.Hour {
		hours := int(diff.Hours())
		if hours == 1 {
			return "1 hour ago"
		}
		return fmt.Sprintf("%d hours ago", hours)
	} else if diff < 7*24*time.Hour {
		days := int(diff.Hours() / 24)
		if days == 1 {
			return "1 day ago"
		}
		return fmt.Sprintf("%d days ago", days)
	} else if diff < 30*24*time.Hour {
		weeks := int(diff.Hours() / (7 * 24))
		if weeks == 1 {
			return "1 week ago"
		}
		return fmt.Sprintf("%d weeks ago", weeks)
	} else if diff < 365*24*time.Hour {
		months := int(diff.Hours() / (30 * 24))
		if months == 1 {
			return "1 month ago"
		}
		return fmt.Sprintf("%d months ago", months)
	} else {
		years := int(diff.Hours() / (365 * 24))
		if years == 1 {
			return "1 year ago"
		}
		return fmt.Sprintf("%d years ago", years)
	}
}

// truncate shortens a string to the specified length
func truncate(s string, length int) string {
	if len(s) <= length {
		return s
	}
	return s[:length] + "..."
}

// Math functions
func add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

func multiply(a, b int) int {
	return a * b
}

func divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

func mod(a, b int) int {
	if b == 0 {
		return 0
	}
	return a % b
}

// Comparison functions (for when you need to use them in templates)
func eq(a, b interface{}) bool {
	return a == b
}

func ne(a, b interface{}) bool {
	return a != b
}

func gt(a, b interface{}) bool {
	switch a := a.(type) {
	case int:
		if b, ok := b.(int); ok {
			return a > b
		}
	case float64:
		if b, ok := b.(float64); ok {
			return a > b
		}
	case string:
		if b, ok := b.(string); ok {
			return a > b
		}
	}
	return false
}

func ge(a, b interface{}) bool {
	switch a := a.(type) {
	case int:
		if b, ok := b.(int); ok {
			return a >= b
		}
	case float64:
		if b, ok := b.(float64); ok {
			return a >= b
		}
	case string:
		if b, ok := b.(string); ok {
			return a >= b
		}
	}
	return false
}

func lt(a, b interface{}) bool {
	switch a := a.(type) {
	case int:
		if b, ok := b.(int); ok {
			return a < b
		}
	case float64:
		if b, ok := b.(float64); ok {
			return a < b
		}
	case string:
		if b, ok := b.(string); ok {
			return a < b
		}
	}
	return false
}

func le(a, b interface{}) bool {
	switch a := a.(type) {
	case int:
		if b, ok := b.(int); ok {
			return a <= b
		}
	case float64:
		if b, ok := b.(float64); ok {
			return a <= b
		}
	case string:
		if b, ok := b.(string); ok {
			return a <= b
		}
	}
	return false
}

// Logical functions
func and(a, b bool) bool {
	return a && b
}

func or(a, b bool) bool {
	return a || b
}

func not(a bool) bool {
	return !a
}

// Utility functions
func defaultVal(defaultVal, val interface{}) interface{} {
	if val == nil || val == "" || val == false || val == 0 {
		return defaultVal
	}
	return val
}

func safeHTML(s string) template.HTML {
	return template.HTML(s)
}

func replace(old, new, s string) string {
	return strings.ReplaceAll(s, old, new)
}

func split(sep, s string) []string {
	return strings.Split(s, sep)
}

func join(sep string, elems []string) string {
	return strings.Join(elems, sep)
}

// Collection functions
func dict(values ...interface{}) (map[string]interface{}, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("invalid dict call")
	}
	dict := make(map[string]interface{}, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings")
		}
		dict[key] = values[i+1]
	}
	return dict, nil
}

func slice(elems ...interface{}) []interface{} {
	return elems
}

func pluck(field string, maps []map[string]interface{}) []interface{} {
	result := make([]interface{}, len(maps))
	for i, m := range maps {
		result[i] = m[field]
	}
	return result
}

func uniq(items []interface{}) []interface{} {
	seen := make(map[interface{}]bool)
	result := []interface{}{}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

func first(items []interface{}) interface{} {
	if len(items) > 0 {
		return items[0]
	}
	return nil
}

func last(items []interface{}) interface{} {
	if len(items) > 0 {
		return items[len(items)-1]
	}
	return nil
}

func reverse(items []interface{}) []interface{} {
	result := make([]interface{}, len(items))
	for i, j := 0, len(items)-1; i < len(items); i, j = i+1, j-1 {
		result[i] = items[j]
	}
	return result
}

func sort(items []interface{}) []interface{} {
	// Simple string sorting for demonstration
	// In production, you might want more sophisticated sorting
	strItems := make([]string, len(items))
	for i, item := range items {
		strItems[i] = fmt.Sprintf("%v", item)
	}
	//sort.Strings(strItems)

	result := make([]interface{}, len(strItems))
	for i, item := range strItems {
		result[i] = item
	}
	return result
}

func where(field string, value interface{}, maps []map[string]interface{}) []map[string]interface{} {
	result := []map[string]interface{}{}
	for _, m := range maps {
		if m[field] == value {
			result = append(result, m)
		}
	}
	return result
}

// JSON functions
func toJSON(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(b)
}

func prettyJSON(v interface{}) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "null"
	}
	return string(b)
}
