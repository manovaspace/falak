package revisions

import (
	"maps"
	"strings"
)

// RedactedPlaceholder replaces masked non-identifier values on read.
const RedactedPlaceholder = "[masked]"

// MaskMode controls how a sensitive field is obscured when the caller lacks the
// unmasking permission.
type MaskMode int

const (
	// MaskRedact replaces the entire value with RedactedPlaceholder.
	MaskRedact MaskMode = iota
	// MaskLast4 keeps only the final four characters of a string identifier.
	MaskLast4
)

// MaskValue returns a masked representation of value according to mode.
// Nil values stay nil so absence is not turned into a fake value.
func MaskValue(value any, mode MaskMode) any {
	if value == nil {
		return nil
	}
	if mode == MaskLast4 {
		if text, ok := value.(string); ok {
			trimmed := strings.TrimSpace(text)
			if trimmed == "" {
				return value
			}
			runes := []rune(trimmed)
			if len(runes) <= 4 {
				return "****"
			}
			return "****" + string(runes[len(runes)-4:])
		}
	}
	return RedactedPlaceholder
}

// MaskMap returns a deep copy of src with every key present in rules masked.
// Nested maps and slices of maps (such as extras and line items) are masked
// recursively.
func MaskMap(src map[string]any, rules map[string]MaskMode) map[string]any {
	if src == nil {
		return nil
	}
	out := make(map[string]any, len(src))
	for k, v := range src {
		if mode, ok := rules[k]; ok {
			out[k] = MaskValue(v, mode)
			continue
		}
		out[k] = maskNested(v, rules)
	}
	return out
}

// MaskChanges returns a copy of changes where any top-level field in rules has
// its Before and After values masked, and nested structures (such as extras or
// lines) have sensitive nested keys masked recursively.
func MaskChanges(changes []Change, rules map[string]MaskMode) []Change {
	if len(changes) == 0 || len(rules) == 0 {
		out := make([]Change, len(changes))
		copy(out, changes)
		return out
	}
	out := make([]Change, len(changes))
	for i, ch := range changes {
		if mode, ok := rules[ch.Field]; ok {
			out[i] = Change{
				Field:  ch.Field,
				Before: MaskValue(ch.Before, mode),
				After:  MaskValue(ch.After, mode),
			}
			continue
		}
		out[i] = Change{
			Field:  ch.Field,
			Before: maskNested(ch.Before, rules),
			After:  maskNested(ch.After, rules),
		}
	}
	return out
}

func maskNested(value any, rules map[string]MaskMode) any {
	switch typed := value.(type) {
	case map[string]any:
		return MaskMap(typed, rules)
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = maskNested(item, rules)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(typed))
		for i, item := range typed {
			out[i] = MaskMap(item, rules)
		}
		return out
	default:
		return value
	}
}

// MergeMaskRules combines rule maps, giving later maps precedence.
func MergeMaskRules(ruleSets ...map[string]MaskMode) map[string]MaskMode {
	merged := make(map[string]MaskMode)
	for _, set := range ruleSets {
		maps.Copy(merged, set)
	}
	return merged
}
