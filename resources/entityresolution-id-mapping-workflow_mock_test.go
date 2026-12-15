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

type mockEntityResolutionIDMappingWorkflowClient struct {
	mock.Mock
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockEntityResolutionIDMappingWorkflowClient) ListIdMappingWorkflows(ctx context.Context,
	params *entityresolution.ListIdMappingWorkflowsInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListIdMappingWorkflowsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListIdMappingWorkflowsOutput), args.Error(1)
}

func (m *mockEntityResolutionIDMappingWorkflowClient) ListTagsForResource(ctx context.Context,
	params *entityresolution.ListTagsForResourceInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListTagsForResourceOutput), args.Error(1)
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockEntityResolutionIDMappingWorkflowClient) DeleteIdMappingWorkflow(ctx context.Context,
	params *entityresolution.DeleteIdMappingWorkflowInput, _ ...func(*entityresolution.Options),
) (*entityresolution.DeleteIdMappingWorkflowOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.DeleteIdMappingWorkflowOutput), args.Error(1)
}

func Test_EntityResolutionIDMappingWorkflow_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EntityResolutionIDMappingWorkflow{
		Name:      ptr.String("erimw-name"),
		ARN:       ptr.String("erimw-arn"),
		CreatedAt: &now,
		Tags:      map[string]string{"erimw-tag": "erimw-tag-value"},
	}

	props := r.Properties()

	a.Equal("erimw-name", props.Get("Name"))
	a.Equal("erimw-arn", props.Get("ARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("erimw-tag-value", props.Get("tag:erimw-tag"))
}

func Test_EntityResolutionIDMappingWorkflow_String(t *testing.T) {
	a := assert.New(t)

	r := &EntityResolutionIDMappingWorkflow{
		Name: ptr.String("erimw-name-string"),
	}

	a.Equal("erimw-name-string", r.String())
}

func Test_Mock_EntityResolutionIDMappingWorkflow_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEntityResolutionIDMappingWorkflowClient)

	r := &EntityResolutionIDMappingWorkflow{
		svc:  mockSvc,
		Name: ptr.String("erimw-name-remove"),
	}

	mockSvc.On("DeleteIdMappingWorkflow", mock.Anything, &entityresolution.DeleteIdMappingWorkflowInput{
		WorkflowName: ptr.String("erimw-name-remove"),
	}).Return(&entityresolution.DeleteIdMappingWorkflowOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EntityResolutionIDMappingWorkflow_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "erimw-tag"
	tagValue := "erimw-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEntityResolutionIDMappingWorkflowClient)

	firstPage := mock.MatchedBy(func(in *entityresolution.ListIdMappingWorkflowsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *entityresolution.ListIdMappingWorkflowsInput) bool {
		return aws.ToString(in.NextToken) == "erimw-page-2"
	})

	page1 := &entityresolution.ListIdMappingWorkflowsOutput{
		WorkflowSummaries: []entityresolutiontypes.IdMappingWorkflowSummary{
			{
				WorkflowName: ptr.String("erimw-name-0"),
				WorkflowArn:  ptr.String("erimw-arn-0"),
				CreatedAt:    &now,
			},
		},
		NextToken: ptr.String("erimw-page-2"),
	}
	mockSvc.On("ListIdMappingWorkflows", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &entityresolution.ListIdMappingWorkflowsOutput{
		WorkflowSummaries: []entityresolutiontypes.IdMappingWorkflowSummary{
			{
				WorkflowName: ptr.String("erimw-name-1"),
				WorkflowArn:  ptr.String("erimw-arn-1"),
				CreatedAt:    &now,
			},
		},
	}
	mockSvc.On("ListIdMappingWorkflows", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&entityresolution.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := EntityResolutionIDMappingWorkflowLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EntityResolutionIDMappingWorkflow)
	a.Equal("erimw-name-0", aws.ToString(r.Name))
	a.Equal("erimw-arn-0", aws.ToString(r.ARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EntityResolutionIDMappingWorkflow)
	a.Equal("erimw-name-1", aws.ToString(r.Name))
	a.Equal("erimw-arn-1", aws.ToString(r.ARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
