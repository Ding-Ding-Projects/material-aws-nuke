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

func expectOmicsReferenceStores(mockSvc *mockOmicsClient) {
	mockSvc.On("ListReferenceStores", mock.Anything, mock.MatchedBy(func(in *omics.ListReferenceStoresInput) bool {
		return in.NextToken == nil
	})).Return(&omics.ListReferenceStoresOutput{
		ReferenceStores: []omicstypes.ReferenceStoreDetail{{Id: ptr.String("ref-store-1"), Name: ptr.String("genomes")}},
		NextToken:       ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListReferenceStores", mock.Anything, mock.MatchedBy(func(in *omics.ListReferenceStoresInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&omics.ListReferenceStoresOutput{
		ReferenceStores: []omicstypes.ReferenceStoreDetail{{Id: ptr.String("ref-store-2")}},
	}, nil).Once()
}

func Test_Mock_OmicsReferenceStore_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)
	expectOmicsReferenceStores(mockSvc)

	lister := OmicsReferenceStoreLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("genomes", resources[0].(*OmicsReferenceStore).String())
	a.Equal("ref-store-2", resources[1].(*OmicsReferenceStore).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsReferenceStore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteReferenceStore", mock.Anything, &omics.DeleteReferenceStoreInput{
		Id: ptr.String("ref-store-1"),
	}).Return(&omics.DeleteReferenceStoreOutput{}, nil).Once()

	r := OmicsReferenceStore{svc: mockSvc, ID: ptr.String("ref-store-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsReferenceStore_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsReferenceStore{ID: ptr.String("ref-store-1"), Name: ptr.String("genomes")}

	props := r.Properties()
	a.Equal("ref-store-1", props.Get("ID"))
	a.Equal("genomes", props.Get("Name"))
}
