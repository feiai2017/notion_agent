package model

type DailyReviewRequest struct {
	Date     string   `json:"date,omitempty"`
	Summary  string   `json:"summary"`
	Done     []string `json:"done,omitempty"`
	Problems []string `json:"problems,omitempty"`
	Tomorrow []string `json:"tomorrow,omitempty"`
	Mood     string   `json:"mood,omitempty"`
}

type WeeklyReviewRequest struct {
	WeekStart     string   `json:"week_start,omitempty"`
	WeekEnd       string   `json:"week_end,omitempty"`
	Summary       string   `json:"summary"`
	Wins          []string `json:"wins,omitempty"`
	Problems      []string `json:"problems,omitempty"`
	NextWeekFocus []string `json:"next_week_focus,omitempty"`
}

type Review struct {
	ID      string         `json:"id,omitempty"`
	Name    string         `json:"name"`
	Type    string         `json:"type"`
	Date    string         `json:"date,omitempty"`
	Summary string         `json:"summary"`
	Content string         `json:"content,omitempty"`
	Raw     map[string]any `json:"raw,omitempty"`
}

type CreateReviewResponse struct {
	OK     bool   `json:"ok"`
	DryRun bool   `json:"dry_run"`
	Review Review `json:"review"`
}
