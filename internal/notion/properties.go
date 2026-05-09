package notion

import "strings"

func titleProperty(value string) map[string]any {
	return map[string]any{
		"title": []map[string]any{
			{"text": map[string]any{"content": value}},
		},
	}
}

func richTextProperty(value string) map[string]any {
	return map[string]any{
		"rich_text": []map[string]any{
			{"text": map[string]any{"content": value}},
		},
	}
}

func selectProperty(value string) map[string]any {
	return map[string]any{"select": map[string]any{"name": value}}
}

func statusProperty(value string) map[string]any {
	return map[string]any{"status": map[string]any{"name": value}}
}

func dateProperty(value string) map[string]any {
	return map[string]any{"date": map[string]any{"start": value}}
}

func clearDateProperty() map[string]any {
	return map[string]any{"date": nil}
}

func relationProperty(pageID string) map[string]any {
	return map[string]any{
		"relation": []map[string]any{{"id": pageID}},
	}
}

func clearRelationProperty() map[string]any {
	return map[string]any{"relation": []map[string]any{}}
}

func stringValue(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	return ""
}

func readTitle(value any) string {
	prop, _ := value.(map[string]any)
	items, _ := prop["title"].([]any)
	var out strings.Builder
	for _, item := range items {
		part, _ := item.(map[string]any)
		out.WriteString(stringValue(part["plain_text"]))
	}
	return out.String()
}

func readRichText(value any) string {
	prop, _ := value.(map[string]any)
	items, _ := prop["rich_text"].([]any)
	var out strings.Builder
	for _, item := range items {
		part, _ := item.(map[string]any)
		out.WriteString(stringValue(part["plain_text"]))
	}
	return out.String()
}

func readOptionName(value any) string {
	prop, _ := value.(map[string]any)
	for _, key := range []string{"status", "select"} {
		option, _ := prop[key].(map[string]any)
		if name := stringValue(option["name"]); name != "" {
			return name
		}
	}
	return ""
}

func readDate(value any) string {
	prop, _ := value.(map[string]any)
	date, _ := prop["date"].(map[string]any)
	return stringValue(date["start"])
}

func readCheckbox(value any) bool {
	prop, _ := value.(map[string]any)
	checked, _ := prop["checkbox"].(bool)
	return checked
}

func readFirstRelationID(value any) string {
	prop, _ := value.(map[string]any)
	items, _ := prop["relation"].([]any)
	for _, item := range items {
		relation, _ := item.(map[string]any)
		if id := stringValue(relation["id"]); id != "" {
			return id
		}
	}
	return ""
}

func getProperty(properties map[string]any, candidates []string) any {
	for _, name := range candidates {
		if value, ok := properties[name]; ok {
			return value
		}
	}
	return nil
}

func GetTitle(properties map[string]any, candidates []string) string {
	return readTitle(getProperty(properties, candidates))
}

func GetRichText(properties map[string]any, candidates []string) string {
	return readRichText(getProperty(properties, candidates))
}

func GetStatusOrSelect(properties map[string]any, candidates []string) string {
	return readOptionName(getProperty(properties, candidates))
}

func GetDate(properties map[string]any, candidates []string) string {
	return readDate(getProperty(properties, candidates))
}

func GetFirstRelationID(properties map[string]any, candidates []string) string {
	return readFirstRelationID(getProperty(properties, candidates))
}
