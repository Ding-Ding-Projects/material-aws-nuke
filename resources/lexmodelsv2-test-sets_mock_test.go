package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/lexmodelsv2"
	lexmodelsv2types "github.com/aws/aws-sdk-go-v2/service/lexmodelsv2/types"
)

type mockLexModelsV2TestSetClient struct {
	mock.Mock
}

func (m *mockLexModelsV2TestSetClient) ListTestSets(
	ctx context.Context, params *lexmodelsv2.ListTestSetsInput, _ ...func(*lexmodelsv2.Options),
) (*lexmodelsv2.ListTestSetsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lexmodelsv2.ListTestSetsOutput), args.Error(1)
}

func (m *mockLexModelsV2TestSetClient) DeleteTestSet(
	ctx context.Context, params *lexmodelsv2.DeleteTestSetInput, _ ...func(*lexmodelsv2.Options),
) (*lexmodelsv2.DeleteTestSetOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lexmodelsv2.DeleteTestSetOutput), args.Error(1)
}

func Test_Mock_LexModelsV2TestSet_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLexModelsV2TestSetClient)
	firstPage := mock.MatchedBy(func(in *lexmodelsv2.ListTestSetsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lexmodelsv2.ListTestSetsInput) bool {
		return ptr.ToString(in.NextToken) == "LexModelsV2TestSet-page-2"
	})

	page1 := &lexmodelsv2.ListTestSetsOutput{
		TestSets: []lexmodelsv2types.TestSetSummary{{
			TestSetId:        ptr.String("test-id"),
			TestSetName:      ptr.String("test-name"),
			Status:           lexmodelsv2types.TestSetStatusReady,
			Description:      ptr.String("test-description"),
			CreationDateTime: ptr.Time(now),
		}},
		NextToken: ptr.String("LexModelsV2TestSet-page-2"),
	}
	page2 := &lexmodelsv2.ListTestSetsOutput{
		TestSets: []lexmodelsv2types.TestSetSummary{{
			TestSetId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListTestSets", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListTestSets", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LexModelsV2TestSetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LexModelsV2TestSet)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal(string(lexmodelsv2types.TestSetStatusReady), first.Status)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*LexModelsV2TestSet)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LexModelsV2TestSet_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLexModelsV2TestSetClient)
	resource := LexModelsV2TestSet{
		svc:         mockSvc,
		ID:          ptr.String("test-id"),
		Name:        ptr.String("test-name"),
		Status:      string(lexmodelsv2types.TestSetStatusReady),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteTestSet", mock.Anything, &lexmodelsv2.DeleteTestSetInput{
		TestSetId: resource.ID,
	}).Return(&lexmodelsv2.DeleteTestSetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LexModelsV2TestSet_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LexModelsV2TestSet{
		ID:          ptr.String("test-id"),
		Name:        ptr.String("test-name"),
		Status:      string(lexmodelsv2types.TestSetStatusReady),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal(string(lexmodelsv2types.TestSetStatusReady), props.Get("Status"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}

func Test_LexModelsV2TestSet_Filter(t *testing.T) {
	a := assert.New(t)

	filtered := LexModelsV2TestSet{Status: string(lexmodelsv2types.TestSetStatusDeleting)}
	err := filtered.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "already being deleted")

	kept := LexModelsV2TestSet{Status: string(lexmodelsv2types.TestSetStatusReady)}
	a.Nil(kept.Filter())
}
