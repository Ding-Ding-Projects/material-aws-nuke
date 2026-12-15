package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"
	greengrasstypes "github.com/aws/aws-sdk-go-v2/service/greengrass/types"
)

type mockGreengrassCoreDefinitionClient struct {
	mock.Mock
}

func (m *mockGreengrassCoreDefinitionClient) ListCoreDefinitions(
	ctx context.Context, params *greengrass.ListCoreDefinitionsInput, _ ...func(*greengrass.Options),
) (*greengrass.ListCoreDefinitionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.ListCoreDefinitionsOutput), args.Error(1)
}

func (m *mockGreengrassCoreDefinitionClient) DeleteCoreDefinition(
	ctx context.Context, params *greengrass.DeleteCoreDefinitionInput, _ ...func(*greengrass.Options),
) (*greengrass.DeleteCoreDefinitionOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.DeleteCoreDefinitionOutput), args.Error(1)
}

func Test_Mock_GreengrassCoreDefinition_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassCoreDefinitionClient)
	firstPage := mock.MatchedBy(func(in *greengrass.ListCoreDefinitionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrass.ListCoreDefinitionsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassCoreDefinition-page-2"
	})

	page1 := &greengrass.ListCoreDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id:                ptr.String("def-id"),
			Name:              ptr.String("test-name"),
			Arn:               ptr.String("test-arn"),
			LatestVersion:     ptr.String("test-latest-version"),
			CreationTimestamp: ptr.String("2024-01-01T00:00:00.000Z"),
			Tags:              map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String("GreengrassCoreDefinition-page-2"),
	}
	page2 := &greengrass.ListCoreDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id: ptr.String("def-id-2"),
		}},
	}

	mockSvc.On("ListCoreDefinitions", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListCoreDefinitions", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassCoreDefinitionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassCoreDefinition)
	a.Equal("def-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-latest-version", *first.LatestVersion)
	a.Equal("2024-01-01T00:00:00.000Z", *first.CreatedAt)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*GreengrassCoreDefinition)
	a.Equal("def-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassCoreDefinition_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassCoreDefinitionClient)
	resource := GreengrassCoreDefinition{
		svc:           mockSvc,
		ID:            ptr.String("def-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		LatestVersion: ptr.String("test-latest-version"),
		CreatedAt:     ptr.String("2024-01-01T00:00:00.000Z"),
		Tags:          map[string]string{"Environment": "test"},
	}

	mockSvc.On("DeleteCoreDefinition", mock.Anything, &greengrass.DeleteCoreDefinitionInput{
		CoreDefinitionId: resource.ID,
	}).Return(&greengrass.DeleteCoreDefinitionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassCoreDefinition_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GreengrassCoreDefinition{
		ID:            ptr.String("def-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		LatestVersion: ptr.String("test-latest-version"),
		CreatedAt:     ptr.String("2024-01-01T00:00:00.000Z"),
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("def-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-latest-version", props.Get("LatestVersion"))
	a.Equal("2024-01-01T00:00:00.000Z", props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))

	a.Equal("test-name", resource.String())
}
