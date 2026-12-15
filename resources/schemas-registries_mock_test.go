package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/schemas"
	schemastypes "github.com/aws/aws-sdk-go-v2/service/schemas/types"
)

// mockSchemasClient implements the client interfaces of the EventBridge Schemas resources.
type mockSchemasClient struct {
	mock.Mock
}

func (m *mockSchemasClient) ListRegistries(ctx context.Context, params *schemas.ListRegistriesInput,
	_ ...func(*schemas.Options)) (*schemas.ListRegistriesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*schemas.ListRegistriesOutput), args.Error(1)
}

func (m *mockSchemasClient) DeleteRegistry(ctx context.Context, params *schemas.DeleteRegistryInput,
	_ ...func(*schemas.Options)) (*schemas.DeleteRegistryOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*schemas.DeleteRegistryOutput), args.Error(1)
}

func (m *mockSchemasClient) ListSchemas(ctx context.Context, params *schemas.ListSchemasInput,
	_ ...func(*schemas.Options)) (*schemas.ListSchemasOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*schemas.ListSchemasOutput), args.Error(1)
}

func (m *mockSchemasClient) DeleteSchema(ctx context.Context, params *schemas.DeleteSchemaInput,
	_ ...func(*schemas.Options)) (*schemas.DeleteSchemaOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*schemas.DeleteSchemaOutput), args.Error(1)
}

func (m *mockSchemasClient) ListDiscoverers(ctx context.Context, params *schemas.ListDiscoverersInput,
	_ ...func(*schemas.Options)) (*schemas.ListDiscoverersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*schemas.ListDiscoverersOutput), args.Error(1)
}

func (m *mockSchemasClient) DeleteDiscoverer(ctx context.Context, params *schemas.DeleteDiscovererInput,
	_ ...func(*schemas.Options)) (*schemas.DeleteDiscovererOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*schemas.DeleteDiscovererOutput), args.Error(1)
}

func expectSchemasRegistries(mockSvc *mockSchemasClient) {
	mockSvc.On("ListRegistries", mock.Anything, mock.MatchedBy(func(in *schemas.ListRegistriesInput) bool {
		return in.NextToken == nil
	})).Return(&schemas.ListRegistriesOutput{
		Registries: []schemastypes.RegistrySummary{
			{RegistryName: ptr.String("aws.events")},
			{RegistryName: ptr.String("custom"), Tags: map[string]string{"Environment": "test"}},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListRegistries", mock.Anything, mock.MatchedBy(func(in *schemas.ListRegistriesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&schemas.ListRegistriesOutput{
		Registries: []schemastypes.RegistrySummary{
			{RegistryName: ptr.String("discovered-schemas")},
		},
	}, nil).Once()
}

func Test_Mock_SchemasRegistry_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSchemasClient)
	expectSchemasRegistries(mockSvc)

	lister := SchemasRegistryLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.NotNil(resources[0].(*SchemasRegistry).Filter())
	a.Nil(resources[1].(*SchemasRegistry).Filter())
	a.Equal("test", resources[1].(*SchemasRegistry).Tags["Environment"])
	a.Nil(resources[2].(*SchemasRegistry).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SchemasRegistry_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSchemasClient)

	mockSvc.On("DeleteRegistry", mock.Anything, &schemas.DeleteRegistryInput{
		RegistryName: ptr.String("custom"),
	}).Return(&schemas.DeleteRegistryOutput{}, nil).Once()

	r := SchemasRegistry{svc: mockSvc, Name: ptr.String("custom")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_SchemasRegistry_Properties(t *testing.T) {
	a := assert.New(t)

	r := SchemasRegistry{
		Name: ptr.String("custom"),
		ARN:  ptr.String("arn:aws:schemas:us-east-2:012345678901:registry/custom"),
		Tags: map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("custom", props.Get("Name"))
	a.Equal("arn:aws:schemas:us-east-2:012345678901:registry/custom", props.Get("ARN"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("custom", r.String())
}
