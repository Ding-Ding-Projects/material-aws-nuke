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

func Test_Mock_OmicsRunGroup_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("ListRunGroups", mock.Anything, mock.MatchedBy(func(in *omics.ListRunGroupsInput) bool {
		return in.StartingToken == nil
	})).Return(&omics.ListRunGroupsOutput{
		Items:     []omicstypes.RunGroupListItem{{Id: ptr.String("rg-1"), Name: ptr.String("batch"), MaxRuns: ptr.Int32(5)}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListRunGroups", mock.Anything, mock.MatchedBy(func(in *omics.ListRunGroupsInput) bool {
		return in.StartingToken != nil && *in.StartingToken == mockNextPageToken
	})).Return(&omics.ListRunGroupsOutput{
		Items: []omicstypes.RunGroupListItem{{Id: ptr.String("rg-2")}},
	}, nil).Once()

	lister := OmicsRunGroupLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("batch", resources[0].(*OmicsRunGroup).String())
	a.Equal("rg-2", resources[1].(*OmicsRunGroup).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsRunGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteRunGroup", mock.Anything, &omics.DeleteRunGroupInput{
		Id: ptr.String("rg-1"),
	}).Return(&omics.DeleteRunGroupOutput{}, nil).Once()

	r := OmicsRunGroup{svc: mockSvc, ID: ptr.String("rg-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsRunGroup_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsRunGroup{ID: ptr.String("rg-1"), Name: ptr.String("batch"), MaxCpus: ptr.Int32(64), MaxRuns: ptr.Int32(5)}

	props := r.Properties()
	a.Equal("rg-1", props.Get("ID"))
	a.Equal("batch", props.Get("Name"))
	a.Equal("64", props.Get("MaxCpus"))
	a.Equal("5", props.Get("MaxRuns"))
}
