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

type mockMediaPackageVODPackagingGroupClient struct {
	mock.Mock
}

func (m *mockMediaPackageVODPackagingGroupClient) ListPackagingGroups(ctx context.Context,
	params *mediapackagevod.ListPackagingGroupsInput, _ ...func(*mediapackagevod.Options),
) (*mediapackagevod.ListPackagingGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagevod.ListPackagingGroupsOutput), args.Error(1)
}

func (m *mockMediaPackageVODPackagingGroupClient) DeletePackagingGroup(ctx context.Context,
	params *mediapackagevod.DeletePackagingGroupInput, _ ...func(*mediapackagevod.Options),
) (*mediapackagevod.DeletePackagingGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagevod.DeletePackagingGroupOutput), args.Error(1)
}

func Test_Mock_MediaPackageVODPackagingGroup_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageVODPackagingGroupClient)

	mockSvc.On("ListPackagingGroups", mock.Anything, mock.MatchedBy(func(in *mediapackagevod.ListPackagingGroupsInput) bool {
		return in.NextToken == nil
	})).Return(&mediapackagevod.ListPackagingGroupsOutput{
		PackagingGroups: []mediapackagevodtypes.PackagingGroup{
			{
				Id:                    ptr.String("id-1"),
				Arn:                   ptr.String("arn-1"),
				DomainName:            ptr.String("domainname-1"),
				ApproximateAssetCount: ptr.Int32(5),
				CreatedAt:             ptr.String("2026-01-02T03:04:05Z"),
				Tags:                  map[string]string{"Environment": "test"},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListPackagingGroups", mock.Anything, mock.MatchedBy(func(in *mediapackagevod.ListPackagingGroupsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediapackagevod.ListPackagingGroupsOutput{
		PackagingGroups: []mediapackagevodtypes.PackagingGroup{
			{
				Id:                    ptr.String("id-2"),
				Arn:                   ptr.String("arn-2"),
				DomainName:            ptr.String("domainname-2"),
				ApproximateAssetCount: ptr.Int32(5),
				CreatedAt:             ptr.String("2026-01-02T03:04:05Z"),
				Tags:                  map[string]string{"Environment": "test"},
			},
		},
	}, nil).Once()

	lister := MediaPackageVODPackagingGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaPackageVODPackagingGroup)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("domainname-1", ptr.ToString(first.DomainName))
	a.Equal("2026-01-02T03:04:05Z", ptr.ToString(first.CreatedAt))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaPackageVODPackagingGroup)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaPackageVODPackagingGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageVODPackagingGroupClient)

	resource := MediaPackageVODPackagingGroup{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeletePackagingGroup", mock.Anything, &mediapackagevod.DeletePackagingGroupInput{
		Id: resource.ID,
	}).Return(&mediapackagevod.DeletePackagingGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaPackageVODPackagingGroup_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODPackagingGroup{
		ID:                    ptr.String("id-1"),
		ARN:                   ptr.String("arn-1"),
		DomainName:            ptr.String("domainname-1"),
		ApproximateAssetCount: ptr.Int32(5),
		CreatedAt:             ptr.String("2026-01-02T03:04:05Z"),
		Tags:                  map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("domainname-1", props.Get("DomainName"))
	a.Equal("5", props.Get("ApproximateAssetCount"))
	a.Equal("2026-01-02T03:04:05Z", props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaPackageVODPackagingGroup_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODPackagingGroup{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}

func Test_MediaPackageVODPackagingGroup_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageVODPackagingGroup{}
	a.Equal([]string{
		MediaPackageVODAssetResource,
		MediaPackageVODPackagingConfigurationResource,
	}, resource.DependsOn())
}
