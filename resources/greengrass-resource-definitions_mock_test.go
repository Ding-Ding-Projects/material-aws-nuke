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

type mockGreengrassResourceDefinitionClient struct {
	mock.Mock
}

func (m *mockGreengrassResourceDefinitionClient) ListResourceDefinitions(
	ctx context.Context, params *greengrass.ListResourceDefinitionsInput, _ ...func(*greengrass.Options),
) (*greengrass.ListResourceDefinitionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.ListResourceDefinitionsOutput), args.Error(1)
}

func (m *mockGreengrassResourceDefinitionClient) DeleteResourceDefinition(
	ctx context.Context, params *greengrass.DeleteResourceDefinitionInput, _ ...func(*greengrass.Options),
) (*greengrass.DeleteResourceDefinitionOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.DeleteResourceDefinitionOutput), args.Error(1)
}

func Test_Mock_GreengrassResourceDefinition_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassResourceDefinitionClient)
	firstPage := mock.MatchedBy(func(in *greengrass.ListResourceDefinitionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrass.ListResourceDefinitionsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassResourceDefinition-page-2"
	})

	page1 := &greengrass.ListResourceDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id:                ptr.String("def-id"),
			Name:              ptr.String("test-name"),
			Arn:               ptr.String("test-arn"),
			LatestVersion:     ptr.String("test-latest-version"),
			CreationTimestamp: ptr.String("2024-01-01T00:00:00.000Z"),
			Tags:              map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String("GreengrassResourceDefinition-page-2"),
	}
	page2 := &greengrass.ListResourceDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id: ptr.String("def-id-2"),
		}},
	}

	mockSvc.On("ListResourceDefinitions", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListResourceDefinitions", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassResourceDefinitionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassResourceDefinition)
	a.Equal("def-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-latest-version", *first.LatestVersion)
	a.Equal("2024-01-01T00:00:00.000Z", *first.CreatedAt)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*GreengrassResourceDefinition)
	a.Equal("def-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassResourceDefinition_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassResourceDefinitionClient)
	resource := GreengrassResourceDefinition{
		svc:           mockSvc,
		ID:            ptr.String("def-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		LatestVersion: ptr.String("test-latest-version"),
		CreatedAt:     ptr.String("2024-01-01T00:00:00.000Z"),
		Tags:          map[string]string{"Environment": "test"},
	}

	mockSvc.On("DeleteResourceDefinition", mock.Anything, &greengrass.DeleteResourceDefinitionInput{
		ResourceDefinitionId: resource.ID,
	}).Return(&greengrass.DeleteResourceDefinitionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassResourceDefinition_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GreengrassResourceDefinition{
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
