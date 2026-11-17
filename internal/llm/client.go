package llm

import "context"

type LLMClient interface {
	GeneratePlan(ctx context.Context, req *PlanRequest) (*PlanResponse, error)
	EvaluateTaskCompletion(ctx context.Context, req *EvaluationRequest) (*EvaluationResponse, error)
}

type MockClient struct {
	PlanResponse       *PlanResponse
	PlanErr            error
	EvaluationResponse *EvaluationResponse
	EvalErr            error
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
