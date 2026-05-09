package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"notion_agent/internal/model"
)

type ReviewRepository interface {
	CreateReview(ctx context.Context, review model.Review) (model.Review, error)
}

type ReviewService struct {
	repo     ReviewRepository
	dryRun   bool
	timezone string
}

func NewReviewService(repo ReviewRepository, dryRun bool, timezone string) *ReviewService {
	return &ReviewService{repo: repo, dryRun: dryRun, timezone: timezone}
}

func (s *ReviewService) CreateDailyReview(ctx context.Context, req model.DailyReviewRequest) (model.Review, bool, error) {
	req.Summary = strings.TrimSpace(req.Summary)
	if req.Summary == "" {
		return model.Review{}, s.dryRun, errors.New("summary is required")
	}
	if req.Date == "" {
		req.Date = model.TodayIn(s.timezone)
	}
	if err := model.ValidateDate(req.Date); err != nil {
		return model.Review{}, s.dryRun, err
	}

	review := model.Review{
		Name:    "Daily Review " + req.Date,
		Type:    "Daily",
		Date:    req.Date,
		Summary: req.Summary,
		Content: renderDailyContent(req),
	}
	if s.dryRun {
		return review, true, nil
	}
	created, err := s.repo.CreateReview(ctx, review)
	return created, false, err
}

func (s *ReviewService) CreateWeeklyReview(ctx context.Context, req model.WeeklyReviewRequest) (model.Review, bool, error) {
	req.Summary = strings.TrimSpace(req.Summary)
	if req.Summary == "" {
		return model.Review{}, s.dryRun, errors.New("summary is required")
	}
	if err := model.ValidateDate(req.WeekStart); err != nil {
		return model.Review{}, s.dryRun, err
	}
	if err := model.ValidateDate(req.WeekEnd); err != nil {
		return model.Review{}, s.dryRun, err
	}

	date := req.WeekStart
	if date == "" {
		date = model.TodayIn(s.timezone)
	}
	review := model.Review{
		Name:    fmt.Sprintf("Weekly Review %s - %s", req.WeekStart, req.WeekEnd),
		Type:    "Weekly",
		Date:    date,
		Summary: req.Summary,
		Content: renderWeeklyContent(req),
	}
	if s.dryRun {
		return review, true, nil
	}
	created, err := s.repo.CreateReview(ctx, review)
	return created, false, err
}

func renderDailyContent(req model.DailyReviewRequest) string {
	return joinSections([]section{
		{"Done", req.Done},
		{"Problems", req.Problems},
		{"Tomorrow", req.Tomorrow},
		{"Mood", single(req.Mood)},
	})
}

func renderWeeklyContent(req model.WeeklyReviewRequest) string {
	return joinSections([]section{
		{"Wins", req.Wins},
		{"Problems", req.Problems},
		{"Next week focus", req.NextWeekFocus},
	})
}

type section struct {
	title string
	items []string
}

func joinSections(sections []section) string {
	var b strings.Builder
	for _, section := range sections {
		if len(section.items) == 0 {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(section.title)
		b.WriteString(":\n")
		for _, item := range section.items {
			if strings.TrimSpace(item) == "" {
				continue
			}
			b.WriteString("- ")
			b.WriteString(item)
			b.WriteString("\n")
		}
	}
	return strings.TrimSpace(b.String())
}

func single(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return []string{value}
}
