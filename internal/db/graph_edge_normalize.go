package db

import (
	"encoding/json"
	"fmt"
	"strings"
)

func normalizeGraphTriple(from, relation, to string) (string, string, string, error) {
	from = strings.TrimSpace(from)
	relation = strings.TrimSpace(relation)
	to = strings.TrimSpace(to)
	if from == "" || relation == "" || to == "" {
		return "", "", "", fmt.Errorf("from, relation, to required")
	}
	if len(from) > 512 || len(relation) > 128 || len(to) > 512 {
		return "", "", "", fmt.Errorf("from/relation/to too long")
	}
	return from, relation, to, nil
}

func normalizeGraphProps(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "{}", nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return "", fmt.Errorf("props must be json object")
	}
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func normalizeGraphTagsJSON(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "[]", nil
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return "", fmt.Errorf("tags must be json string array")
	}
	seen := make(map[string]struct{}, len(tags))
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func graphTagLikePattern(tag string) string {
	tag = strings.TrimSpace(tag)
	tag = strings.ReplaceAll(tag, `\`, `\\`)
	tag = strings.ReplaceAll(tag, `"`, `\"`)
	return `%"` + tag + `"%`
}

func graphEdgeHasTag(tagsJSON, tag string) bool {
	tag = strings.TrimSpace(tag)
	if tag == "" {
		return true
	}
	var tags []string
	if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
		return false
	}
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}

// NormalizeGraphPropsExported 供 web 层解析 JSON body。
func NormalizeGraphPropsExported(raw string) (string, error) { return normalizeGraphProps(raw) }

// NormalizeGraphTagsExported 供 web 层解析 JSON body。
func NormalizeGraphTagsExported(raw string) (string, error) { return normalizeGraphTagsJSON(raw) }
