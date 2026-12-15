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

func Test_Mock_OmicsReadSet_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)
	expectOmicsSequenceStores(mockSvc)

	mockSvc.On("ListReadSets", mock.Anything, mock.MatchedBy(func(in *omics.ListReadSetsInput) bool {
		return *in.SequenceStoreId == "seq-1" && in.NextToken == nil
	})).Return(&omics.ListReadSetsOutput{
		ReadSets: []omicstypes.ReadSetListItem{{
			Id:       ptr.String("rs-1"),
			Status:   omicstypes.ReadSetStatusActive,
			FileType: omicstypes.FileTypeFastq,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListReadSets", mock.Anything, mock.MatchedBy(func(in *omics.ListReadSetsInput) bool {
		return *in.SequenceStoreId == "seq-1" && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&omics.ListReadSetsOutput{
		ReadSets: []omicstypes.ReadSetListItem{{
			Id:     ptr.String("rs-2"),
			Status: omicstypes.ReadSetStatusDeleting,
		}},
	}, nil).Once()
	mockSvc.On("ListReadSets", mock.Anything, mock.MatchedBy(func(in *omics.ListReadSetsInput) bool {
		return *in.SequenceStoreId == "seq-2"
	})).Return(&omics.ListReadSetsOutput{}, nil).Once()

	lister := OmicsReadSetLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*OmicsReadSet)
	a.Equal("seq-1", *first.SequenceStoreID)
	a.Equal("FASTQ", first.FileType)
	a.Nil(first.Filter())
	a.NotNil(resources[1].(*OmicsReadSet).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsReadSet_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("BatchDeleteReadSet", mock.Anything, &omics.BatchDeleteReadSetInput{
		Ids:             []string{"rs-1"},
		SequenceStoreId: ptr.String("seq-1"),
	}).Return(&omics.BatchDeleteReadSetOutput{}, nil).Once()

	r := OmicsReadSet{svc: mockSvc, ID: ptr.String("rs-1"), SequenceStoreID: ptr.String("seq-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsReadSet_Remove_BatchError(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("BatchDeleteReadSet", mock.Anything, mock.Anything).Return(&omics.BatchDeleteReadSetOutput{
		Errors: []omicstypes.ReadSetBatchError{{
			Id:      ptr.String("rs-1"),
			Code:    ptr.String("ConflictException"),
			Message: ptr.String("read set is being imported"),
		}},
	}, nil).Once()

	r := OmicsReadSet{svc: mockSvc, ID: ptr.String("rs-1"), SequenceStoreID: ptr.String("seq-1")}
	err := r.Remove(context.TODO())
	a.NotNil(err)
	a.Contains(err.Error(), "read set is being imported")
	mockSvc.AssertExpectations(t)
}

func Test_OmicsReadSet_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsReadSet{
		ID:              ptr.String("rs-1"),
		Name:            ptr.String("sample-a"),
		SequenceStoreID: ptr.String("seq-1"),
		Status:          "ACTIVE",
		SampleID:        ptr.String("sample"),
		SubjectID:       ptr.String("subject"),
	}

	props := r.Properties()
	a.Equal("rs-1", props.Get("ID"))
	a.Equal("seq-1", props.Get("SequenceStoreID"))
	a.Equal("sample", props.Get("SampleID"))
	a.Equal("subject", props.Get("SubjectID"))
	a.Equal("seq-1 -> rs-1", r.String())
}
