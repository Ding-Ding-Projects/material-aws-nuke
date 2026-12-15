package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/personalize"
	personalizetypes "github.com/aws/aws-sdk-go-v2/service/personalize/types"
)

type mockPersonalizeSchemaClient struct {
	mock.Mock
}

func (m *mockPersonalizeSchemaClient) ListSchemas(ctx context.Context,
	params *personalize.ListSchemasInput, _ ...func(*personalize.Options),
) (*personalize.ListSchemasOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListSchemasOutput), args.Error(1)
}

func (m *mockPersonalizeSchemaClient) DeleteSchema(ctx context.Context,
	params *personalize.DeleteSchemaInput, _ ...func(*personalize.Options),
) (*personalize.DeleteSchemaOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteSchemaOutput), args.Error(1)
}

func Test_Mock_PersonalizeSchema_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeSchemaClient)

	mockSvc.On("ListSchemas", mock.Anything, mock.MatchedBy(func(in *personalize.ListSchemasInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListSchemasOutput{
		Schemas: []personalizetypes.DatasetSchemaSummary{
			{
				Name:                ptr.String("name-1"),
				SchemaArn:           ptr.String("arn-1"),
				Domain:              personalizetypes.DomainEcommerce,
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSchemas", mock.Anything, mock.MatchedBy(func(in *personalize.ListSchemasInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListSchemasOutput{
		Schemas: []personalizetypes.DatasetSchemaSummary{
			{
				Name:                ptr.String("name-2"),
				SchemaArn:           ptr.String("arn-2"),
				Domain:              personalizetypes.DomainEcommerce,
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
	}, nil).Once()

	lister := PersonalizeSchemaLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeSchema)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal(string(personalizetypes.DomainEcommerce), first.Domain)

	second := resources[1].(*PersonalizeSchema)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeSchema_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeSchemaClient)

	resource := PersonalizeSchema{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteSchema", mock.Anything, &personalize.DeleteSchemaInput{
		SchemaArn: resource.ARN,
	}).Return(&personalize.DeleteSchemaOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeSchema_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeSchema{
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		Domain:        string(personalizetypes.DomainEcommerce),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(string(personalizetypes.DomainEcommerce), props.Get("Domain"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
}

func Test_PersonalizeSchema_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeSchema{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeSchema_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeSchema{}
	a.Equal([]string{
		PersonalizeDatasetResource,
	}, resource.DependsOn())
}
