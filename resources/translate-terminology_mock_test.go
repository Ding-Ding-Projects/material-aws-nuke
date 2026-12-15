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

type mockTranslateClient struct {
	mock.Mock
}

func (m *mockTranslateClient) ListTerminologies(ctx context.Context, params *translate.ListTerminologiesInput,
	_ ...func(*translate.Options)) (*translate.ListTerminologiesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*translate.ListTerminologiesOutput), args.Error(1)
}

func (m *mockTranslateClient) DeleteTerminology(ctx context.Context, params *translate.DeleteTerminologyInput,
	_ ...func(*translate.Options)) (*translate.DeleteTerminologyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*translate.DeleteTerminologyOutput), args.Error(1)
}

func (m *mockTranslateClient) ListParallelData(ctx context.Context, params *translate.ListParallelDataInput,
	_ ...func(*translate.Options)) (*translate.ListParallelDataOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*translate.ListParallelDataOutput), args.Error(1)
}

func (m *mockTranslateClient) DeleteParallelData(ctx context.Context, params *translate.DeleteParallelDataInput,
	_ ...func(*translate.Options)) (*translate.DeleteParallelDataOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*translate.DeleteParallelDataOutput), args.Error(1)
}

func Test_Mock_TranslateTerminology_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTranslateClient)

	mockSvc.On("ListTerminologies", mock.Anything,
		mock.MatchedBy(func(in *translate.ListTerminologiesInput) bool { return in.NextToken == nil })).
		Return(&translate.ListTerminologiesOutput{
			TerminologyPropertiesList: []translatetypes.TerminologyProperties{
				{Name: ptr.String("one"), Arn: ptr.String("arn:terminology/one")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListTerminologies", mock.Anything,
		mock.MatchedBy(func(in *translate.ListTerminologiesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&translate.ListTerminologiesOutput{
			TerminologyPropertiesList: []translatetypes.TerminologyProperties{
				{Name: ptr.String("two"), Arn: ptr.String("arn:terminology/two")},
			},
		}, nil).Once()

	lister := TranslateTerminologyLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*TranslateTerminology).String())
	a.Equal("two", resources[1].(*TranslateTerminology).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_TranslateTerminology_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTranslateClient)

	mockSvc.On("DeleteTerminology", mock.Anything, &translate.DeleteTerminologyInput{
		Name: ptr.String("one"),
	}).Return(&translate.DeleteTerminologyOutput{}, nil)

	r := TranslateTerminology{svc: mockSvc, Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_TranslateTerminology_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := TranslateTerminology{
		Name:               ptr.String("one"),
		ARN:                ptr.String("arn:terminology/one"),
		SourceLanguageCode: ptr.String("en"),
		Directionality:     "UNI",
		Format:             "CSV",
		CreatedAt:          &now,
		LastUpdatedAt:      &now,
	}

	props := r.Properties()
	a.Equal("one", props.Get("Name"))
	a.Equal("arn:terminology/one", props.Get("ARN"))
	a.Equal("en", props.Get("SourceLanguageCode"))
	a.Equal("UNI", props.Get("Directionality"))
	a.Equal("CSV", props.Get("Format"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}
