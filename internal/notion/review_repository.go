package notion

import (
	"context"
	"fmt"
	"strings"

	"notion_agent/internal/model"
)

const (
	ReviewFieldName    = "Name"
	ReviewFieldType    = "Type"
	ReviewFieldDate    = "Date"
	ReviewFieldSummary = "Summary"
	ReviewFieldContent = "Content"
)

type ReviewRepository struct {
	client     DatabaseClient
	databaseID string
}

func NewReviewRepository(client DatabaseClient, databaseID string) *ReviewRepository {
	return &ReviewRepository{client: client, databaseID: databaseID}
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review model.Review) (model.Review, error) {
	if strings.TrimSpace(r.databaseID) == "" {
		return model.Review{}, fmt.Errorf("%w: missing notion.review_db_id in config", ErrNotionNotConfigured)
	}

	properties := map[string]any{
		ReviewFieldName:    titleProperty(review.Name),
		ReviewFieldType:    selectProperty(review.Type),
		ReviewFieldSummary: richTextProperty(review.Summary),
	}
	if review.Date != "" {
		properties[ReviewFieldDate] = dateProperty(review.Date)
	}
	if review.Content != "" {
		properties[ReviewFieldContent] = richTextProperty(review.Content)
	}

	raw, err := r.client.CreatePage(ctx, r.databaseID, properties, nil)
	if err != nil {
		return model.Review{}, err
	}
	review.ID = stringValue(raw["id"])
	review.Raw = raw
	return review, nil
}
