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

type mockGreengrassDeviceDefinitionClient struct {
	mock.Mock
}

func (m *mockGreengrassDeviceDefinitionClient) ListDeviceDefinitions(
	ctx context.Context, params *greengrass.ListDeviceDefinitionsInput, _ ...func(*greengrass.Options),
) (*greengrass.ListDeviceDefinitionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.ListDeviceDefinitionsOutput), args.Error(1)
}

func (m *mockGreengrassDeviceDefinitionClient) DeleteDeviceDefinition(
	ctx context.Context, params *greengrass.DeleteDeviceDefinitionInput, _ ...func(*greengrass.Options),
) (*greengrass.DeleteDeviceDefinitionOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.DeleteDeviceDefinitionOutput), args.Error(1)
}

func Test_Mock_GreengrassDeviceDefinition_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassDeviceDefinitionClient)
	firstPage := mock.MatchedBy(func(in *greengrass.ListDeviceDefinitionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrass.ListDeviceDefinitionsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassDeviceDefinition-page-2"
	})

	page1 := &greengrass.ListDeviceDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id:                ptr.String("def-id"),
			Name:              ptr.String("test-name"),
			Arn:               ptr.String("test-arn"),
			LatestVersion:     ptr.String("test-latest-version"),
			CreationTimestamp: ptr.String("2024-01-01T00:00:00.000Z"),
			Tags:              map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String("GreengrassDeviceDefinition-page-2"),
	}
	page2 := &greengrass.ListDeviceDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id: ptr.String("def-id-2"),
		}},
	}

	mockSvc.On("ListDeviceDefinitions", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDeviceDefinitions", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassDeviceDefinitionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassDeviceDefinition)
	a.Equal("def-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-latest-version", *first.LatestVersion)
	a.Equal("2024-01-01T00:00:00.000Z", *first.CreatedAt)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*GreengrassDeviceDefinition)
	a.Equal("def-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassDeviceDefinition_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassDeviceDefinitionClient)
	resource := GreengrassDeviceDefinition{
		svc:           mockSvc,
		ID:            ptr.String("def-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		LatestVersion: ptr.String("test-latest-version"),
		CreatedAt:     ptr.String("2024-01-01T00:00:00.000Z"),
		Tags:          map[string]string{"Environment": "test"},
	}

	mockSvc.On("DeleteDeviceDefinition", mock.Anything, &greengrass.DeleteDeviceDefinitionInput{
		DeviceDefinitionId: resource.ID,
	}).Return(&greengrass.DeleteDeviceDefinitionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassDeviceDefinition_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GreengrassDeviceDefinition{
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
