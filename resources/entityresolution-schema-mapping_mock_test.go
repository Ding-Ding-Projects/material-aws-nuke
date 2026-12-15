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

type mockEntityResolutionSchemaMappingClient struct {
	mock.Mock
}

func (m *mockEntityResolutionSchemaMappingClient) ListSchemaMappings(ctx context.Context,
	params *entityresolution.ListSchemaMappingsInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListSchemaMappingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListSchemaMappingsOutput), args.Error(1)
}

func (m *mockEntityResolutionSchemaMappingClient) ListTagsForResource(ctx context.Context,
	params *entityresolution.ListTagsForResourceInput, _ ...func(*entityresolution.Options),
) (*entityresolution.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockEntityResolutionSchemaMappingClient) DeleteSchemaMapping(ctx context.Context,
	params *entityresolution.DeleteSchemaMappingInput, _ ...func(*entityresolution.Options),
) (*entityresolution.DeleteSchemaMappingOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*entityresolution.DeleteSchemaMappingOutput), args.Error(1)
}

func Test_EntityResolutionSchemaMapping_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EntityResolutionSchemaMapping{
		Name:         ptr.String("ersm-name"),
		ARN:          ptr.String("ersm-arn"),
		HasWorkflows: ptr.Bool(true),
		CreatedAt:    &now,
		Tags:         map[string]string{"ersm-tag": "ersm-tag-value"},
	}

	props := r.Properties()

	a.Equal("ersm-name", props.Get("Name"))
	a.Equal("ersm-arn", props.Get("ARN"))
	a.Equal("true", props.Get("HasWorkflows"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ersm-tag-value", props.Get("tag:ersm-tag"))
}

func Test_EntityResolutionSchemaMapping_String(t *testing.T) {
	a := assert.New(t)

	r := &EntityResolutionSchemaMapping{
		Name: ptr.String("ersm-name-string"),
	}

	a.Equal("ersm-name-string", r.String())
}

func Test_Mock_EntityResolutionSchemaMapping_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEntityResolutionSchemaMappingClient)

	r := &EntityResolutionSchemaMapping{
		svc:  mockSvc,
		Name: ptr.String("ersm-name-remove"),
	}

	mockSvc.On("DeleteSchemaMapping", mock.Anything, &entityresolution.DeleteSchemaMappingInput{
		SchemaName: ptr.String("ersm-name-remove"),
	}).Return(&entityresolution.DeleteSchemaMappingOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EntityResolutionSchemaMapping_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ersm-tag"
	tagValue := "ersm-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEntityResolutionSchemaMappingClient)

	firstPage := mock.MatchedBy(func(in *entityresolution.ListSchemaMappingsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *entityresolution.ListSchemaMappingsInput) bool {
		return aws.ToString(in.NextToken) == "ersm-page-2"
	})

	page1 := &entityresolution.ListSchemaMappingsOutput{
		SchemaList: []entityresolutiontypes.SchemaMappingSummary{
			{
				SchemaName:   ptr.String("ersm-name-0"),
				SchemaArn:    ptr.String("ersm-arn-0"),
				HasWorkflows: ptr.Bool(true),
				CreatedAt:    &now,
			},
		},
		NextToken: ptr.String("ersm-page-2"),
	}
	mockSvc.On("ListSchemaMappings", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &entityresolution.ListSchemaMappingsOutput{
		SchemaList: []entityresolutiontypes.SchemaMappingSummary{
			{
				SchemaName:   ptr.String("ersm-name-1"),
				SchemaArn:    ptr.String("ersm-arn-1"),
				HasWorkflows: ptr.Bool(true),
				CreatedAt:    &now,
			},
		},
	}
	mockSvc.On("ListSchemaMappings", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&entityresolution.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := EntityResolutionSchemaMappingLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EntityResolutionSchemaMapping)
	a.Equal("ersm-name-0", aws.ToString(r.Name))
	a.Equal("ersm-arn-0", aws.ToString(r.ARN))
	a.True(*r.HasWorkflows)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EntityResolutionSchemaMapping)
	a.Equal("ersm-name-1", aws.ToString(r.Name))
	a.Equal("ersm-arn-1", aws.ToString(r.ARN))
	a.True(*r.HasWorkflows)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
