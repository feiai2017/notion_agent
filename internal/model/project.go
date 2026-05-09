package model

type Project struct {
	ID             string         `json:"id,omitempty"`
	Name           string         `json:"name"`
	Status         string         `json:"status,omitempty"`
	URL            string         `json:"url,omitempty"`
	CreatedTime    string         `json:"created_time,omitempty"`
	LastEditedTime string         `json:"last_edited_time,omitempty"`
	IsActive       bool           `json:"is_active"`
	Raw            map[string]any `json:"raw,omitempty"`
}

type ActiveProjectsResponse struct {
	Projects []Project `json:"projects"`
}

type ListProjectsRequest struct {
	Status     string `json:"status,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	IncludeRaw bool   `json:"include_raw,omitempty"`
}
