package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/braket"
	brakettypes "github.com/aws/aws-sdk-go-v2/service/braket/types"
)

type mockBraketQuantumTaskClient struct {
	mock.Mock
}

func (m *mockBraketQuantumTaskClient) SearchQuantumTasks(ctx context.Context, params *braket.SearchQuantumTasksInput,
	_ ...func(*braket.Options)) (*braket.SearchQuantumTasksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*braket.SearchQuantumTasksOutput), args.Error(1)
}

func (m *mockBraketQuantumTaskClient) CancelQuantumTask(ctx context.Context, params *braket.CancelQuantumTaskInput,
	_ ...func(*braket.Options)) (*braket.CancelQuantumTaskOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*braket.CancelQuantumTaskOutput), args.Error(1)
}

func braketStatusFilterIs(in *braket.SearchQuantumTasksInput, status brakettypes.QuantumTaskStatus) bool {
	return len(in.Filters) == 1 && *in.Filters[0].Name == "status" &&
		in.Filters[0].Operator == brakettypes.SearchQuantumTasksFilterOperatorEqual &&
		len(in.Filters[0].Values) == 1 && in.Filters[0].Values[0] == string(status)
}

func Test_Mock_BraketQuantumTask_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBraketQuantumTaskClient)
	tags := map[string]string{"QuantumBudget": "quantum"}

	mockSvc.On("SearchQuantumTasks", mock.Anything, mock.MatchedBy(func(in *braket.SearchQuantumTasksInput) bool {
		return braketStatusFilterIs(in, brakettypes.QuantumTaskStatusCreated)
	})).Return(&braket.SearchQuantumTasksOutput{}, nil).Once()

	mockSvc.On("SearchQuantumTasks", mock.Anything, mock.MatchedBy(func(in *braket.SearchQuantumTasksInput) bool {
		return braketStatusFilterIs(in, brakettypes.QuantumTaskStatusQueued) && in.NextToken == nil
	})).Return(&braket.SearchQuantumTasksOutput{
		QuantumTasks: []brakettypes.QuantumTaskSummary{
			{QuantumTaskArn: ptr.String("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-1"),
				DeviceArn: ptr.String("arn:aws:braket:::device/quantum-simulator/amazon/sv1"),
				Status:    brakettypes.QuantumTaskStatusQueued, Shots: ptr.Int64(100),
				Tags: tags},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("SearchQuantumTasks", mock.Anything, mock.MatchedBy(func(in *braket.SearchQuantumTasksInput) bool {
		return braketStatusFilterIs(in, brakettypes.QuantumTaskStatusQueued) &&
			in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&braket.SearchQuantumTasksOutput{
		QuantumTasks: []brakettypes.QuantumTaskSummary{
			{QuantumTaskArn: ptr.String("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-2"),
				Status: brakettypes.QuantumTaskStatusQueued},
		},
	}, nil).Once()

	mockSvc.On("SearchQuantumTasks", mock.Anything, mock.MatchedBy(func(in *braket.SearchQuantumTasksInput) bool {
		return braketStatusFilterIs(in, brakettypes.QuantumTaskStatusRunning)
	})).Return(&braket.SearchQuantumTasksOutput{
		QuantumTasks: []brakettypes.QuantumTaskSummary{
			{QuantumTaskArn: ptr.String("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-3"),
				Status: brakettypes.QuantumTaskStatusRunning},
		},
	}, nil).Once()

	lister := BraketQuantumTaskLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)

	first := resources[0].(*BraketQuantumTask)
	a.Equal("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-1", first.String())
	a.Equal(string(brakettypes.QuantumTaskStatusQueued), first.Status)
	a.Equal(tags, first.Tags)
	a.Equal("RUNNING", resources[2].(*BraketQuantumTask).Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_BraketQuantumTask_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBraketQuantumTaskClient)

	arn := "arn:aws:braket:us-east-1:123456789012:quantum-task/qt-1"
	mockSvc.On("CancelQuantumTask", mock.Anything, &braket.CancelQuantumTaskInput{
		QuantumTaskArn: ptr.String(arn),
	}).Return(&braket.CancelQuantumTaskOutput{}, nil)

	r := BraketQuantumTask{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_BraketQuantumTask_Filter(t *testing.T) {
	a := assert.New(t)

	for _, status := range braketActiveQuantumTaskStatuses {
		r := BraketQuantumTask{ARN: ptr.String("qt"), Status: string(status)}
		a.Nil(r.Filter(), string(status))
	}

	for _, status := range []brakettypes.QuantumTaskStatus{
		brakettypes.QuantumTaskStatusCancelling, brakettypes.QuantumTaskStatusCancelled,
		brakettypes.QuantumTaskStatusCompleted, brakettypes.QuantumTaskStatusFailed,
	} {
		r := BraketQuantumTask{ARN: ptr.String("qt"), Status: string(status)}
		a.NotNil(r.Filter(), string(status))
	}
}

func Test_BraketQuantumTask_Properties(t *testing.T) {
	a := assert.New(t)

	r := BraketQuantumTask{
		ARN:       ptr.String("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-1"),
		DeviceArn: ptr.String("arn:aws:braket:::device/quantum-simulator/amazon/sv1"),
		Status:    string(brakettypes.QuantumTaskStatusQueued),
		Tags:      map[string]string{"QuantumBudget": "quantum"},
	}

	props := r.Properties()
	a.Equal("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-1", props.Get("ARN"))
	a.Equal("arn:aws:braket:::device/quantum-simulator/amazon/sv1", props.Get("DeviceArn"))
	a.Equal(string(brakettypes.QuantumTaskStatusQueued), props.Get("Status"))
	a.Equal("quantum", props.Get("tag:QuantumBudget"))
	a.Equal("arn:aws:braket:us-east-1:123456789012:quantum-task/qt-1", r.String())
}
