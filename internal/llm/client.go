package llm

import "context"

type LLMClient interface {
	GeneratePlan(ctx context.Context, req *PlanRequest) (*PlanResponse, error)
	EvaluateTaskCompletion(ctx context.Context, req *EvaluationRequest) (*EvaluationResponse, error)
	ExplainFailure(ctx context.Context, req *FailureExplanationRequest) (*FailureExplanationResponse, error)
	GenerateDailyTasks(ctx context.Context, req *DailyTaskPromptRequest) (*DailyTaskPromptResponse, error)
}

type MockClient struct {
	PlanResponse               *PlanResponse
	PlanErr                    error
	EvaluationResponse         *EvaluationResponse
	EvalErr                    error
	FailureExplanationResponse *FailureExplanationResponse
	ExplainErr                 error
	DailyTasksResponse         *DailyTaskPromptResponse
	DailyTasksErr              error
}

var _ LLMClient = (*MockClient)(nil)

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (mc *MockClient) GeneratePlan(ctx context.Context, req *PlanRequest) (*PlanResponse, error) {
	return mc.PlanResponse, mc.PlanErr
}

func (mc *MockClient) EvaluateTaskCompletion(ctx context.Context, req *EvaluationRequest) (*EvaluationResponse, error) {
	return mc.EvaluationResponse, mc.EvalErr
}

func (mc *MockClient) ExplainFailure(ctx context.Context, req *FailureExplanationRequest) (*FailureExplanationResponse, error) {
	return mc.FailureExplanationResponse, mc.ExplainErr
}

func (mc *MockClient) GenerateDailyTasks(ctx context.Context, req *DailyTaskPromptRequest) (*DailyTaskPromptResponse, error) {
	return mc.DailyTasksResponse, mc.DailyTasksErr
}
