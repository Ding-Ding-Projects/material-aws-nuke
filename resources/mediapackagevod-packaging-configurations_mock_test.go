package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mediapackagevod"
	mediapackagevodtypes "github.com/aws/aws-sdk-go-v2/service/mediapackagevod/types"
)

type mockMediaPackageVODPackagingConfigurationClient struct {
	mock.Mock
}

func (m *mockMediaPackageVODPackagingConfigurationClient) ListPackagingConfigurations(ctx context.Context,
	params *mediapackagevod.ListPackagingConfigurationsInput, _ ...func(*mediapackagevod.Options),
) (*mediapackagevod.ListPackagingConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagevod.ListPackagingConfigurationsOutput), args.Error(1)
}

func (m *mockMediaPackageVODPackagingConfigurationClient) DeletePackagingConfiguration(ctx context.Context,
	params *mediapackagevod.DeletePackagingConfigurationInput, _ ...func(*mediapackagevod.Options),
) (*mediapackagevod.DeletePackagingConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagevod.DeletePackagingConfigurationOutput), args.Error(1)
}

func Test_Mock_MediaPackageVODPackagingConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageVODPackagingConfigurationClient)

	mockSvc.On("ListPackagingConfigurations", mock.Anything, mock.MatchedBy(func(in *mediapackagevod.ListPackagingConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&mediapackagevod.ListPackagingConfigurationsOutput{
		PackagingConfigurations: []mediapackagevodtypes.PackagingConfiguration{
			{
				Id:               ptr.String("id-1"),
				Arn:              ptr.String("arn-1"),
				PackagingGroupId: ptr.String("packaginggroupid-1"),
				CreatedAt:        ptr.String("2026-01-02T03:04:05Z"),
				Tags:             map[string]string{"Environment": "test"},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListPackagingConfigurations", mock.Anything, mock.MatchedBy(func(in *mediapackagevod.ListPackagingConfigurationsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediapackagevod.ListPackagingConfigurationsOutput{
		PackagingConfigurations: []mediapackagevodtypes.PackagingConfiguration{
			{
				Id:               ptr.String("id-2"),
				Arn:              ptr.String("arn-2"),
				PackagingGroupId: ptr.String("packaginggroupid-2"),
				CreatedAt:        ptr.String("2026-01-02T03:04:05Z"),
				Tags:             map[string]string{"Environment": "test"},
			},
		},
	}, nil).Once()

	lister := MediaPackageVODPackagingConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaPackageVODPackagingConfiguration)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("packaginggroupid-1", ptr.ToString(first.PackagingGroupID))
	a.Equal("2026-01-02T03:04:05Z", ptr.ToString(first.CreatedAt))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaPackageVODPackagingConfiguration)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaPackageVODPackagingConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageVODPackagingConfigurationClient)

	resource := MediaPackageVODPackagingConfiguration{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeletePackagingConfiguration", mock.Anything, &mediapackagevod.DeletePackagingConfigurationInput{
		Id: resource.ID,
	}).Return(&mediapackagevod.DeletePackagingConfigurationOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaPackageVODPackagingConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODPackagingConfiguration{
		ID:               ptr.String("id-1"),
		ARN:              ptr.String("arn-1"),
		PackagingGroupID: ptr.String("packaginggroupid-1"),
		CreatedAt:        ptr.String("2026-01-02T03:04:05Z"),
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("packaginggroupid-1", props.Get("PackagingGroupID"))
	a.Equal("2026-01-02T03:04:05Z", props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaPackageVODPackagingConfiguration_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODPackagingConfiguration{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}
