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

func Test_Mock_OmicsVariantStore_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("ListVariantStores", mock.Anything, mock.MatchedBy(func(in *omics.ListVariantStoresInput) bool {
		return in.NextToken == nil
	})).Return(&omics.ListVariantStoresOutput{
		VariantStores: []omicstypes.VariantStoreItem{{
			Id:             ptr.String("store-1"),
			Name:           ptr.String("variants"),
			Status:         omicstypes.StoreStatusActive,
			StoreSizeBytes: ptr.Int64(1024),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListVariantStores", mock.Anything, mock.MatchedBy(func(in *omics.ListVariantStoresInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&omics.ListVariantStoresOutput{
		VariantStores: []omicstypes.VariantStoreItem{{
			Id:     ptr.String("store-2"),
			Name:   ptr.String("old"),
			Status: omicstypes.StoreStatusDeleting,
		}},
	}, nil).Once()

	lister := OmicsVariantStoreLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("variants", resources[0].(*OmicsVariantStore).String())
	a.Nil(resources[0].(*OmicsVariantStore).Filter())
	a.NotNil(resources[1].(*OmicsVariantStore).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsVariantStore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteVariantStore", mock.Anything, &omics.DeleteVariantStoreInput{
		Name:  ptr.String("variants"),
		Force: true,
	}).Return(&omics.DeleteVariantStoreOutput{}, nil).Once()

	r := OmicsVariantStore{svc: mockSvc, Name: ptr.String("variants")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsVariantStore_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsVariantStore{
		ID:             ptr.String("store-1"),
		Name:           ptr.String("variants"),
		Status:         "ACTIVE",
		StoreSizeBytes: ptr.Int64(1024),
	}

	props := r.Properties()
	a.Equal("store-1", props.Get("ID"))
	a.Equal("variants", props.Get("Name"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("1024", props.Get("StoreSizeBytes"))
}
