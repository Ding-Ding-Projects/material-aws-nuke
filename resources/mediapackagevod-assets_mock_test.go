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

type mockMediaPackageVODAssetClient struct {
	mock.Mock
}

func (m *mockMediaPackageVODAssetClient) ListAssets(ctx context.Context,
	params *mediapackagevod.ListAssetsInput, _ ...func(*mediapackagevod.Options),
) (*mediapackagevod.ListAssetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagevod.ListAssetsOutput), args.Error(1)
}

func (m *mockMediaPackageVODAssetClient) DeleteAsset(ctx context.Context,
	params *mediapackagevod.DeleteAssetInput, _ ...func(*mediapackagevod.Options),
) (*mediapackagevod.DeleteAssetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagevod.DeleteAssetOutput), args.Error(1)
}

func Test_Mock_MediaPackageVODAsset_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageVODAssetClient)

	mockSvc.On("ListAssets", mock.Anything, mock.MatchedBy(func(in *mediapackagevod.ListAssetsInput) bool {
		return in.NextToken == nil
	})).Return(&mediapackagevod.ListAssetsOutput{
		Assets: []mediapackagevodtypes.AssetShallow{
			{
				Id:               ptr.String("id-1"),
				Arn:              ptr.String("arn-1"),
				PackagingGroupId: ptr.String("packaginggroupid-1"),
				ResourceId:       ptr.String("resourceid-1"),
				SourceArn:        ptr.String("sourcearn-1"),
				CreatedAt:        ptr.String("2026-01-02T03:04:05Z"),
				Tags:             map[string]string{"Environment": "test"},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAssets", mock.Anything, mock.MatchedBy(func(in *mediapackagevod.ListAssetsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediapackagevod.ListAssetsOutput{
		Assets: []mediapackagevodtypes.AssetShallow{
			{
				Id:               ptr.String("id-2"),
				Arn:              ptr.String("arn-2"),
				PackagingGroupId: ptr.String("packaginggroupid-2"),
				ResourceId:       ptr.String("resourceid-2"),
				SourceArn:        ptr.String("sourcearn-2"),
				CreatedAt:        ptr.String("2026-01-02T03:04:05Z"),
				Tags:             map[string]string{"Environment": "test"},
			},
		},
	}, nil).Once()

	lister := MediaPackageVODAssetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaPackageVODAsset)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("packaginggroupid-1", ptr.ToString(first.PackagingGroupID))
	a.Equal("resourceid-1", ptr.ToString(first.ResourceID))
	a.Equal("sourcearn-1", ptr.ToString(first.SourceARN))
	a.Equal("2026-01-02T03:04:05Z", ptr.ToString(first.CreatedAt))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaPackageVODAsset)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaPackageVODAsset_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageVODAssetClient)

	resource := MediaPackageVODAsset{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteAsset", mock.Anything, &mediapackagevod.DeleteAssetInput{
		Id: resource.ID,
	}).Return(&mediapackagevod.DeleteAssetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaPackageVODAsset_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODAsset{
		ID:               ptr.String("id-1"),
		ARN:              ptr.String("arn-1"),
		PackagingGroupID: ptr.String("packaginggroupid-1"),
		ResourceID:       ptr.String("resourceid-1"),
		SourceARN:        ptr.String("sourcearn-1"),
		CreatedAt:        ptr.String("2026-01-02T03:04:05Z"),
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("packaginggroupid-1", props.Get("PackagingGroupID"))
	a.Equal("resourceid-1", props.Get("ResourceID"))
	a.Equal("sourcearn-1", props.Get("SourceARN"))
	a.Equal("2026-01-02T03:04:05Z", props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaPackageVODAsset_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODAsset{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}
