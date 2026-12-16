package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/datasync"
	datasynctypes "github.com/aws/aws-sdk-go-v2/service/datasync/types"
)

// mockDataSyncClient implements the client interfaces of the DataSync resources.
type mockDataSyncClient struct {
	mock.Mock
}

func (m *mockDataSyncClient) ListTasks(ctx context.Context, params *datasync.ListTasksInput,
	_ ...func(*datasync.Options)) (*datasync.ListTasksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datasync.ListTasksOutput), args.Error(1)
}

func (m *mockDataSyncClient) DeleteTask(ctx context.Context, params *datasync.DeleteTaskInput,
	_ ...func(*datasync.Options)) (*datasync.DeleteTaskOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datasync.DeleteTaskOutput), args.Error(1)
}

func (m *mockDataSyncClient) ListLocations(ctx context.Context, params *datasync.ListLocationsInput,
	_ ...func(*datasync.Options)) (*datasync.ListLocationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datasync.ListLocationsOutput), args.Error(1)
}

func (m *mockDataSyncClient) DeleteLocation(ctx context.Context, params *datasync.DeleteLocationInput,
	_ ...func(*datasync.Options)) (*datasync.DeleteLocationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datasync.DeleteLocationOutput), args.Error(1)
}

func (m *mockDataSyncClient) ListAgents(ctx context.Context, params *datasync.ListAgentsInput,
	_ ...func(*datasync.Options)) (*datasync.ListAgentsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datasync.ListAgentsOutput), args.Error(1)
}

func (m *mockDataSyncClient) DeleteAgent(ctx context.Context, params *datasync.DeleteAgentInput,
	_ ...func(*datasync.Options)) (*datasync.DeleteAgentOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datasync.DeleteAgentOutput), args.Error(1)
}

func Test_Mock_DataSyncTask_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDataSyncClient)

	mockSvc.On("ListTasks", mock.Anything, mock.MatchedBy(func(in *datasync.ListTasksInput) bool {
		return in.NextToken == nil
	})).Return(&datasync.ListTasksOutput{
		Tasks: []datasynctypes.TaskListEntry{{
			TaskArn: ptr.String("arn:aws:datasync:us-east-2:012345678901:task/task-1"),
			Name:    ptr.String("copy-1"),
			Status:  datasynctypes.TaskStatusAvailable,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListTasks", mock.Anything, mock.MatchedBy(func(in *datasync.ListTasksInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&datasync.ListTasksOutput{
		Tasks: []datasynctypes.TaskListEntry{{
			TaskArn:  ptr.String("arn:aws:datasync:us-east-2:012345678901:task/task-2"),
			TaskMode: datasynctypes.TaskModeEnhanced,
		}},
	}, nil).Once()

	lister := DataSyncTaskLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("copy-1", resources[0].(*DataSyncTask).String())
	a.Equal("arn:aws:datasync:us-east-2:012345678901:task/task-2", resources[1].(*DataSyncTask).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataSyncTask_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDataSyncClient)
	arn := "arn:aws:datasync:us-east-2:012345678901:task/task-1"

	mockSvc.On("DeleteTask", mock.Anything, &datasync.DeleteTaskInput{
		TaskArn: ptr.String(arn),
	}).Return(&datasync.DeleteTaskOutput{}, nil).Once()

	r := DataSyncTask{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DataSyncTask_Properties(t *testing.T) {
	a := assert.New(t)

	r := DataSyncTask{
		ARN:      ptr.String("arn:aws:datasync:us-east-2:012345678901:task/task-1"),
		Name:     ptr.String("copy-1"),
		Status:   "AVAILABLE",
		TaskMode: "BASIC",
	}

	props := r.Properties()
	a.Equal("arn:aws:datasync:us-east-2:012345678901:task/task-1", props.Get("ARN"))
	a.Equal("copy-1", props.Get("Name"))
	a.Equal("AVAILABLE", props.Get("Status"))
	a.Equal("BASIC", props.Get("TaskMode"))
	a.Equal("copy-1", r.String())
}
