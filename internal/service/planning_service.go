package service

type PlanningService struct{}

func NewPlanningService() *PlanningService {
	return &PlanningService{}
}

// TODO: add weekly planning generation once the LLM parser and Notion schema are stable.
