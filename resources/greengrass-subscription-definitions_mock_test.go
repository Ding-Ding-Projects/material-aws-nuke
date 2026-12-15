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

type mockGreengrassSubscriptionDefinitionClient struct {
	mock.Mock
}

func (m *mockGreengrassSubscriptionDefinitionClient) ListSubscriptionDefinitions(
	ctx context.Context, params *greengrass.ListSubscriptionDefinitionsInput, _ ...func(*greengrass.Options),
) (*greengrass.ListSubscriptionDefinitionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.ListSubscriptionDefinitionsOutput), args.Error(1)
}

func (m *mockGreengrassSubscriptionDefinitionClient) DeleteSubscriptionDefinition(
	ctx context.Context, params *greengrass.DeleteSubscriptionDefinitionInput, _ ...func(*greengrass.Options),
) (*greengrass.DeleteSubscriptionDefinitionOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.DeleteSubscriptionDefinitionOutput), args.Error(1)
}

func Test_Mock_GreengrassSubscriptionDefinition_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassSubscriptionDefinitionClient)
	firstPage := mock.MatchedBy(func(in *greengrass.ListSubscriptionDefinitionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrass.ListSubscriptionDefinitionsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassSubscriptionDefinition-page-2"
	})

	page1 := &greengrass.ListSubscriptionDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id:                ptr.String("def-id"),
			Name:              ptr.String("test-name"),
			Arn:               ptr.String("test-arn"),
			LatestVersion:     ptr.String("test-latest-version"),
			CreationTimestamp: ptr.String("2024-01-01T00:00:00.000Z"),
			Tags:              map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String("GreengrassSubscriptionDefinition-page-2"),
	}
	page2 := &greengrass.ListSubscriptionDefinitionsOutput{
		Definitions: []greengrasstypes.DefinitionInformation{{
			Id: ptr.String("def-id-2"),
		}},
	}

	mockSvc.On("ListSubscriptionDefinitions", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListSubscriptionDefinitions", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassSubscriptionDefinitionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassSubscriptionDefinition)
	a.Equal("def-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-latest-version", *first.LatestVersion)
	a.Equal("2024-01-01T00:00:00.000Z", *first.CreatedAt)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*GreengrassSubscriptionDefinition)
	a.Equal("def-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassSubscriptionDefinition_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassSubscriptionDefinitionClient)
	resource := GreengrassSubscriptionDefinition{
		svc:           mockSvc,
		ID:            ptr.String("def-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		LatestVersion: ptr.String("test-latest-version"),
		CreatedAt:     ptr.String("2024-01-01T00:00:00.000Z"),
		Tags:          map[string]string{"Environment": "test"},
	}

	mockSvc.On("DeleteSubscriptionDefinition", mock.Anything, &greengrass.DeleteSubscriptionDefinitionInput{
		SubscriptionDefinitionId: resource.ID,
	}).Return(&greengrass.DeleteSubscriptionDefinitionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassSubscriptionDefinition_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GreengrassSubscriptionDefinition{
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
