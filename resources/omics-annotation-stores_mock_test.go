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

func Test_Mock_OmicsAnnotationStore_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("ListAnnotationStores", mock.Anything, mock.MatchedBy(func(in *omics.ListAnnotationStoresInput) bool {
		return in.NextToken == nil
	})).Return(&omics.ListAnnotationStoresOutput{
		AnnotationStores: []omicstypes.AnnotationStoreItem{{
			Id:             ptr.String("store-1"),
			Name:           ptr.String("annotations"),
			Status:         omicstypes.StoreStatusActive,
			StoreSizeBytes: ptr.Int64(1024),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListAnnotationStores", mock.Anything, mock.MatchedBy(func(in *omics.ListAnnotationStoresInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&omics.ListAnnotationStoresOutput{
		AnnotationStores: []omicstypes.AnnotationStoreItem{{
			Id:     ptr.String("store-2"),
			Name:   ptr.String("old"),
			Status: omicstypes.StoreStatusDeleting,
		}},
	}, nil).Once()

	lister := OmicsAnnotationStoreLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("annotations", resources[0].(*OmicsAnnotationStore).String())
	a.Nil(resources[0].(*OmicsAnnotationStore).Filter())
	a.NotNil(resources[1].(*OmicsAnnotationStore).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsAnnotationStore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteAnnotationStore", mock.Anything, &omics.DeleteAnnotationStoreInput{
		Name:  ptr.String("annotations"),
		Force: true,
	}).Return(&omics.DeleteAnnotationStoreOutput{}, nil).Once()

	r := OmicsAnnotationStore{svc: mockSvc, Name: ptr.String("annotations")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsAnnotationStore_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsAnnotationStore{
		ID:             ptr.String("store-1"),
		Name:           ptr.String("annotations"),
		Status:         "ACTIVE",
		StoreSizeBytes: ptr.Int64(1024),
	}

	props := r.Properties()
	a.Equal("store-1", props.Get("ID"))
	a.Equal("annotations", props.Get("Name"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("1024", props.Get("StoreSizeBytes"))
}
