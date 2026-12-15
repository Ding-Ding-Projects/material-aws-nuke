package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/devopsguru"
	devopsgurutypes "github.com/aws/aws-sdk-go-v2/service/devopsguru/types"
)

// devOpsGuruTestTagValues are the tag values used for the mocked AWS_TAGS collection.
var devOpsGuruTestTagValues = []string{"web", "api"}

type mockDevOpsGuruResourceCollectionClient struct {
	mock.Mock
}

func (m *mockDevOpsGuruResourceCollectionClient) GetResourceCollection(ctx context.Context,
	params *devopsguru.GetResourceCollectionInput,
	_ ...func(*devopsguru.Options)) (*devopsguru.GetResourceCollectionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*devopsguru.GetResourceCollectionOutput), args.Error(1)
}

func (m *mockDevOpsGuruResourceCollectionClient) UpdateResourceCollection(ctx context.Context,
	params *devopsguru.UpdateResourceCollectionInput,
	_ ...func(*devopsguru.Options)) (*devopsguru.UpdateResourceCollectionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*devopsguru.UpdateResourceCollectionOutput), args.Error(1)
}

func Test_Mock_DevOpsGuruResourceCollection_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDevOpsGuruResourceCollectionClient)

	cfnType := devopsgurutypes.ResourceCollectionTypeAwsCloudFormation
	tagsType := devopsgurutypes.ResourceCollectionTypeAwsTags

	mockSvc.On("GetResourceCollection", mock.Anything, mock.MatchedBy(func(in *devopsguru.GetResourceCollectionInput) bool {
		return in.ResourceCollectionType == cfnType && in.NextToken == nil
	})).Return(&devopsguru.GetResourceCollectionOutput{
		ResourceCollection: &devopsgurutypes.ResourceCollectionFilter{
			CloudFormation: &devopsgurutypes.CloudFormationCollectionFilter{StackNames: []string{"stack-a"}},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("GetResourceCollection", mock.Anything, mock.MatchedBy(func(in *devopsguru.GetResourceCollectionInput) bool {
		return in.ResourceCollectionType == cfnType && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&devopsguru.GetResourceCollectionOutput{
		ResourceCollection: &devopsgurutypes.ResourceCollectionFilter{
			CloudFormation: &devopsgurutypes.CloudFormationCollectionFilter{StackNames: []string{"stack-b"}},
		},
	}, nil).Once()

	mockSvc.On("GetResourceCollection", mock.Anything, mock.MatchedBy(func(in *devopsguru.GetResourceCollectionInput) bool {
		return in.ResourceCollectionType == tagsType && in.NextToken == nil
	})).Return(&devopsguru.GetResourceCollectionOutput{
		ResourceCollection: &devopsgurutypes.ResourceCollectionFilter{
			Tags: []devopsgurutypes.TagCollectionFilter{
				{AppBoundaryKey: ptr.String("devops-guru-app"), TagValues: devOpsGuruTestTagValues[:1]},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("GetResourceCollection", mock.Anything, mock.MatchedBy(func(in *devopsguru.GetResourceCollectionInput) bool {
		return in.ResourceCollectionType == tagsType && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&devopsguru.GetResourceCollectionOutput{
		ResourceCollection: &devopsgurutypes.ResourceCollectionFilter{
			Tags: []devopsgurutypes.TagCollectionFilter{
				{AppBoundaryKey: ptr.String("devops-guru-app"), TagValues: devOpsGuruTestTagValues[1:]},
			},
		},
	}, nil).Once()

	lister := DevOpsGuruResourceCollectionLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.Equal("AWS_CLOUD_FORMATION:stack-a", resources[0].(*DevOpsGuruResourceCollection).String())
	a.Equal("AWS_CLOUD_FORMATION:stack-b", resources[1].(*DevOpsGuruResourceCollection).String())

	tagged := resources[2].(*DevOpsGuruResourceCollection)
	a.Equal("AWS_TAGS:devops-guru-app", tagged.String())
	a.Equal("web,api", tagged.TagValues)
	a.Equal(devOpsGuruTestTagValues, tagged.tagValues)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DevOpsGuruResourceCollection_Remove_Stack(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDevOpsGuruResourceCollectionClient)

	mockSvc.On("UpdateResourceCollection", mock.Anything, &devopsguru.UpdateResourceCollectionInput{
		Action: devopsgurutypes.UpdateResourceCollectionActionRemove,
		ResourceCollection: &devopsgurutypes.UpdateResourceCollectionFilter{
			CloudFormation: &devopsgurutypes.UpdateCloudFormationCollectionFilter{StackNames: []string{"*"}},
		},
	}).Return(&devopsguru.UpdateResourceCollectionOutput{}, nil)

	r := DevOpsGuruResourceCollection{svc: mockSvc, Type: "AWS_CLOUD_FORMATION", StackName: ptr.String("*")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DevOpsGuruResourceCollection_Remove_Tags(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDevOpsGuruResourceCollectionClient)

	mockSvc.On("UpdateResourceCollection", mock.Anything, &devopsguru.UpdateResourceCollectionInput{
		Action: devopsgurutypes.UpdateResourceCollectionActionRemove,
		ResourceCollection: &devopsgurutypes.UpdateResourceCollectionFilter{
			Tags: []devopsgurutypes.UpdateTagCollectionFilter{
				{AppBoundaryKey: ptr.String("devops-guru-app"), TagValues: devOpsGuruTestTagValues},
			},
		},
	}).Return(&devopsguru.UpdateResourceCollectionOutput{}, nil)

	r := DevOpsGuruResourceCollection{
		svc:            mockSvc,
		Type:           "AWS_TAGS",
		AppBoundaryKey: ptr.String("devops-guru-app"),
		TagValues:      "web,api",
		tagValues:      devOpsGuruTestTagValues,
	}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DevOpsGuruResourceCollection_Properties(t *testing.T) {
	a := assert.New(t)

	r := DevOpsGuruResourceCollection{
		Type:           "AWS_TAGS",
		AppBoundaryKey: ptr.String("devops-guru-app"),
		TagValues:      "web,api",
	}

	props := r.Properties()
	a.Equal("AWS_TAGS", props.Get("Type"))
	a.Equal("devops-guru-app", props.Get("AppBoundaryKey"))
	a.Equal("web,api", props.Get("TagValues"))
	a.Equal("AWS_TAGS:devops-guru-app", r.String())

	stack := DevOpsGuruResourceCollection{Type: "AWS_CLOUD_FORMATION", StackName: ptr.String("stack-a")}
	a.Equal("stack-a", stack.Properties().Get("StackName"))
}
