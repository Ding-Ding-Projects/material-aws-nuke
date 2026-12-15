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

type mockEntityResolutionIDNamespaceClient struct {
	mock.Mock
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockEntityResolutionIDNamespaceClient) ListIdNamespaces(ctx context.Context,
	params *entityresolution.ListIdNamespacesInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListIdNamespacesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListIdNamespacesOutput), args.Error(1)
}

func (m *mockEntityResolutionIDNamespaceClient) ListTagsForResource(ctx context.Context,
	params *entityresolution.ListTagsForResourceInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListTagsForResourceOutput), args.Error(1)
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockEntityResolutionIDNamespaceClient) DeleteIdNamespace(ctx context.Context,
	params *entityresolution.DeleteIdNamespaceInput, _ ...func(*entityresolution.Options),
) (*entityresolution.DeleteIdNamespaceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.DeleteIdNamespaceOutput), args.Error(1)
}

func Test_EntityResolutionIDNamespace_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EntityResolutionIDNamespace{
		Name:      ptr.String("erin-name"),
		ARN:       ptr.String("erin-arn"),
		Type:      "erin-type",
		CreatedAt: &now,
		Tags:      map[string]string{"erin-tag": "erin-tag-value"},
	}

	props := r.Properties()

	a.Equal("erin-name", props.Get("Name"))
	a.Equal("erin-arn", props.Get("ARN"))
	a.Equal("erin-type", props.Get("Type"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("erin-tag-value", props.Get("tag:erin-tag"))
}

func Test_EntityResolutionIDNamespace_String(t *testing.T) {
	a := assert.New(t)

	r := &EntityResolutionIDNamespace{
		Name: ptr.String("erin-name-string"),
	}

	a.Equal("erin-name-string", r.String())
}

func Test_Mock_EntityResolutionIDNamespace_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEntityResolutionIDNamespaceClient)

	r := &EntityResolutionIDNamespace{
		svc:  mockSvc,
		Name: ptr.String("erin-name-remove"),
	}

	mockSvc.On("DeleteIdNamespace", mock.Anything, &entityresolution.DeleteIdNamespaceInput{
		IdNamespaceName: ptr.String("erin-name-remove"),
	}).Return(&entityresolution.DeleteIdNamespaceOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EntityResolutionIDNamespace_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "erin-tag"
	tagValue := "erin-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEntityResolutionIDNamespaceClient)

	firstPage := mock.MatchedBy(func(in *entityresolution.ListIdNamespacesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *entityresolution.ListIdNamespacesInput) bool {
		return aws.ToString(in.NextToken) == "erin-page-2"
	})

	page1 := &entityresolution.ListIdNamespacesOutput{
		IdNamespaceSummaries: []entityresolutiontypes.IdNamespaceSummary{
			{
				IdNamespaceName: ptr.String("erin-name-0"),
				IdNamespaceArn:  ptr.String("erin-arn-0"),
				Type:            "erin-type-0",
				CreatedAt:       &now,
			},
		},
		NextToken: ptr.String("erin-page-2"),
	}
	mockSvc.On("ListIdNamespaces", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &entityresolution.ListIdNamespacesOutput{
		IdNamespaceSummaries: []entityresolutiontypes.IdNamespaceSummary{
			{
				IdNamespaceName: ptr.String("erin-name-1"),
				IdNamespaceArn:  ptr.String("erin-arn-1"),
				Type:            "erin-type-1",
				CreatedAt:       &now,
			},
		},
	}
	mockSvc.On("ListIdNamespaces", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&entityresolution.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := EntityResolutionIDNamespaceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EntityResolutionIDNamespace)
	a.Equal("erin-name-0", aws.ToString(r.Name))
	a.Equal("erin-arn-0", aws.ToString(r.ARN))
	a.Equal("erin-type-0", r.Type)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EntityResolutionIDNamespace)
	a.Equal("erin-name-1", aws.ToString(r.Name))
	a.Equal("erin-arn-1", aws.ToString(r.ARN))
	a.Equal("erin-type-1", r.Type)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
