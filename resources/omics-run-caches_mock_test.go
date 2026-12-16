package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/omics"
	omicstypes "github.com/aws/aws-sdk-go-v2/service/omics/types"
)

func Test_Mock_OmicsRunCache_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("ListRunCaches", mock.Anything, mock.MatchedBy(func(in *omics.ListRunCachesInput) bool {
		return in.StartingToken == nil
	})).Return(&omics.ListRunCachesOutput{
		Items: []omicstypes.RunCacheListItem{{
			Id:     ptr.String("cache-1"),
			Name:   ptr.String("shared"),
			Status: omicstypes.RunCacheStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListRunCaches", mock.Anything, mock.MatchedBy(func(in *omics.ListRunCachesInput) bool {
		return in.StartingToken != nil && *in.StartingToken == mockNextPageToken
	})).Return(&omics.ListRunCachesOutput{
		Items: []omicstypes.RunCacheListItem{{Id: ptr.String("cache-2"), Status: omicstypes.RunCacheStatusDeleted}},
	}, nil).Once()

	lister := OmicsRunCacheLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("shared", resources[0].(*OmicsRunCache).String())
	a.Nil(resources[0].(*OmicsRunCache).Filter())
	a.NotNil(resources[1].(*OmicsRunCache).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsRunCache_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteRunCache", mock.Anything, &omics.DeleteRunCacheInput{
		Id: ptr.String("cache-1"),
	}).Return(&omics.DeleteRunCacheOutput{}, nil).Once()

	r := OmicsRunCache{svc: mockSvc, ID: ptr.String("cache-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsRunCache_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsRunCache{
		ID:            ptr.String("cache-1"),
		Name:          ptr.String("shared"),
		Status:        "ACTIVE",
		CacheBehavior: "CACHE_ALWAYS",
		CacheS3URI:    ptr.String("s3://bucket/cache/"),
	}

	props := r.Properties()
	a.Equal("cache-1", props.Get("ID"))
	a.Equal("CACHE_ALWAYS", props.Get("CacheBehavior"))
	a.Equal("s3://bucket/cache/", props.Get("CacheS3URI"))
}
