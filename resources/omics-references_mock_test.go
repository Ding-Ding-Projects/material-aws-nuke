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

func Test_Mock_OmicsReference_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)
	expectOmicsReferenceStores(mockSvc)

	mockSvc.On("ListReferences", mock.Anything, mock.MatchedBy(func(in *omics.ListReferencesInput) bool {
		return *in.ReferenceStoreId == "ref-store-1" && in.NextToken == nil
	})).Return(&omics.ListReferencesOutput{
		References: []omicstypes.ReferenceListItem{{Id: ptr.String("ref-1"), Status: omicstypes.ReferenceStatusActive}},
		NextToken:  ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListReferences", mock.Anything, mock.MatchedBy(func(in *omics.ListReferencesInput) bool {
		return *in.ReferenceStoreId == "ref-store-1" && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&omics.ListReferencesOutput{
		References: []omicstypes.ReferenceListItem{{Id: ptr.String("ref-2"), Status: omicstypes.ReferenceStatusDeleted}},
	}, nil).Once()
	mockSvc.On("ListReferences", mock.Anything, mock.MatchedBy(func(in *omics.ListReferencesInput) bool {
		return *in.ReferenceStoreId == "ref-store-2"
	})).Return(&omics.ListReferencesOutput{}, nil).Once()

	lister := OmicsReferenceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("ref-store-1 -> ref-1", resources[0].(*OmicsReference).String())
	a.Nil(resources[0].(*OmicsReference).Filter())
	a.NotNil(resources[1].(*OmicsReference).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsReference_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteReference", mock.Anything, &omics.DeleteReferenceInput{
		Id:               ptr.String("ref-1"),
		ReferenceStoreId: ptr.String("ref-store-1"),
	}).Return(&omics.DeleteReferenceOutput{}, nil).Once()

	r := OmicsReference{svc: mockSvc, ID: ptr.String("ref-1"), ReferenceStoreID: ptr.String("ref-store-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsReference_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsReference{
		ID:               ptr.String("ref-1"),
		Name:             ptr.String("hg38"),
		ReferenceStoreID: ptr.String("ref-store-1"),
		Status:           "ACTIVE",
	}

	props := r.Properties()
	a.Equal("ref-1", props.Get("ID"))
	a.Equal("hg38", props.Get("Name"))
	a.Equal("ref-store-1", props.Get("ReferenceStoreID"))
	a.Equal("ACTIVE", props.Get("Status"))
}
