package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/entityresolution"
	entityresolutiontypes "github.com/aws/aws-sdk-go-v2/service/entityresolution/types"
)

type mockEntityResolutionMatchingWorkflowClient struct {
	mock.Mock
}

func (m *mockEntityResolutionMatchingWorkflowClient) ListMatchingWorkflows(ctx context.Context,
	params *entityresolution.ListMatchingWorkflowsInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListMatchingWorkflowsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListMatchingWorkflowsOutput), args.Error(1)
}

func (m *mockEntityResolutionMatchingWorkflowClient) ListTagsForResource(ctx context.Context,
	params *entityresolution.ListTagsForResourceInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockEntityResolutionMatchingWorkflowClient) DeleteMatchingWorkflow(ctx context.Context,
	params *entityresolution.DeleteMatchingWorkflowInput, _ ...func(*entityresolution.Options),
) (*entityresolution.DeleteMatchingWorkflowOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.DeleteMatchingWorkflowOutput), args.Error(1)
}

func Test_EntityResolutionMatchingWorkflow_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EntityResolutionMatchingWorkflow{
		Name:           ptr.String("ermw-name"),
		ARN:            ptr.String("ermw-arn"),
		ResolutionType: "ermw-resolution-type",
		CreatedAt:      &now,
		Tags:           map[string]string{"ermw-tag": "ermw-tag-value"},
	}

	props := r.Properties()

	a.Equal("ermw-name", props.Get("Name"))
	a.Equal("ermw-arn", props.Get("ARN"))
	a.Equal("ermw-resolution-type", props.Get("ResolutionType"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ermw-tag-value", props.Get("tag:ermw-tag"))
}

func Test_EntityResolutionMatchingWorkflow_String(t *testing.T) {
	a := assert.New(t)

	r := &EntityResolutionMatchingWorkflow{
		Name: ptr.String("ermw-name-string"),
	}

	a.Equal("ermw-name-string", r.String())
}

func Test_Mock_EntityResolutionMatchingWorkflow_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEntityResolutionMatchingWorkflowClient)

	r := &EntityResolutionMatchingWorkflow{
		svc:  mockSvc,
		Name: ptr.String("ermw-name-remove"),
	}

	mockSvc.On("DeleteMatchingWorkflow", mock.Anything, &entityresolution.DeleteMatchingWorkflowInput{
		WorkflowName: ptr.String("ermw-name-remove"),
	}).Return(&entityresolution.DeleteMatchingWorkflowOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EntityResolutionMatchingWorkflow_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ermw-tag"
	tagValue := "ermw-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEntityResolutionMatchingWorkflowClient)

	firstPage := mock.MatchedBy(func(in *entityresolution.ListMatchingWorkflowsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *entityresolution.ListMatchingWorkflowsInput) bool {
		return aws.ToString(in.NextToken) == "ermw-page-2"
	})

	page1 := &entityresolution.ListMatchingWorkflowsOutput{
		WorkflowSummaries: []entityresolutiontypes.MatchingWorkflowSummary{
			{
				WorkflowName:   ptr.String("ermw-name-0"),
				WorkflowArn:    ptr.String("ermw-arn-0"),
				ResolutionType: "ermw-resolution-type-0",
				CreatedAt:      &now,
			},
		},
		NextToken: ptr.String("ermw-page-2"),
	}
	mockSvc.On("ListMatchingWorkflows", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &entityresolution.ListMatchingWorkflowsOutput{
		WorkflowSummaries: []entityresolutiontypes.MatchingWorkflowSummary{
			{
				WorkflowName:   ptr.String("ermw-name-1"),
				WorkflowArn:    ptr.String("ermw-arn-1"),
				ResolutionType: "ermw-resolution-type-1",
				CreatedAt:      &now,
			},
		},
	}
	mockSvc.On("ListMatchingWorkflows", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&entityresolution.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := EntityResolutionMatchingWorkflowLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EntityResolutionMatchingWorkflow)
	a.Equal("ermw-name-0", aws.ToString(r.Name))
	a.Equal("ermw-arn-0", aws.ToString(r.ARN))
	a.Equal("ermw-resolution-type-0", r.ResolutionType)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EntityResolutionMatchingWorkflow)
	a.Equal("ermw-name-1", aws.ToString(r.Name))
	a.Equal("ermw-arn-1", aws.ToString(r.ARN))
	a.Equal("ermw-resolution-type-1", r.ResolutionType)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
