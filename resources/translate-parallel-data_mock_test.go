package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/translate"
	translatetypes "github.com/aws/aws-sdk-go-v2/service/translate/types"
)

func Test_Mock_TranslateParallelData_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTranslateClient)

	mockSvc.On("ListParallelData", mock.Anything,
		mock.MatchedBy(func(in *translate.ListParallelDataInput) bool { return in.NextToken == nil })).
		Return(&translate.ListParallelDataOutput{
			ParallelDataPropertiesList: []translatetypes.ParallelDataProperties{
				{Name: ptr.String("one"), Status: translatetypes.ParallelDataStatusActive},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListParallelData", mock.Anything,
		mock.MatchedBy(func(in *translate.ListParallelDataInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&translate.ListParallelDataOutput{
			ParallelDataPropertiesList: []translatetypes.ParallelDataProperties{
				{Name: ptr.String("two"), Status: translatetypes.ParallelDataStatusDeleting},
			},
		}, nil).Once()

	lister := TranslateParallelDataLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*TranslateParallelData).String())
	a.Nil(resources[0].(*TranslateParallelData).Filter())
	a.NotNil(resources[1].(*TranslateParallelData).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_TranslateParallelData_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTranslateClient)

	mockSvc.On("DeleteParallelData", mock.Anything, &translate.DeleteParallelDataInput{
		Name: ptr.String("one"),
	}).Return(&translate.DeleteParallelDataOutput{}, nil)

	r := TranslateParallelData{svc: mockSvc, Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_TranslateParallelData_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := TranslateParallelData{
		Name:               ptr.String("one"),
		ARN:                ptr.String("arn:parallel-data/one"),
		Status:             "ACTIVE",
		SourceLanguageCode: ptr.String("en"),
		CreatedAt:          &now,
	}

	props := r.Properties()
	a.Equal("one", props.Get("Name"))
	a.Equal("arn:parallel-data/one", props.Get("ARN"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("en", props.Get("SourceLanguageCode"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}

func Test_Mock_TranslateParallelData_Filter(t *testing.T) {
	a := assert.New(t)

	a.Nil((&TranslateParallelData{Status: "FAILED"}).Filter())
	a.NotNil((&TranslateParallelData{Status: "DELETING"}).Filter())
}
