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

type mockLexModelsV2BotClient struct {
	mock.Mock
}

func (m *mockLexModelsV2BotClient) ListBots(
	ctx context.Context, params *lexmodelsv2.ListBotsInput, _ ...func(*lexmodelsv2.Options),
) (*lexmodelsv2.ListBotsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lexmodelsv2.ListBotsOutput), args.Error(1)
}

func (m *mockLexModelsV2BotClient) DeleteBot(
	ctx context.Context, params *lexmodelsv2.DeleteBotInput, _ ...func(*lexmodelsv2.Options),
) (*lexmodelsv2.DeleteBotOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lexmodelsv2.DeleteBotOutput), args.Error(1)
}

func Test_Mock_LexModelsV2Bot_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLexModelsV2BotClient)
	firstPage := mock.MatchedBy(func(in *lexmodelsv2.ListBotsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lexmodelsv2.ListBotsInput) bool {
		return ptr.ToString(in.NextToken) == "LexModelsV2Bot-page-2"
	})

	page1 := &lexmodelsv2.ListBotsOutput{
		BotSummaries: []lexmodelsv2types.BotSummary{{
			BotId:               ptr.String("test-id"),
			BotName:             ptr.String("test-name"),
			BotStatus:           lexmodelsv2types.BotStatusAvailable,
			BotType:             lexmodelsv2types.BotTypeBot,
			Description:         ptr.String("test-description"),
			LatestBotVersion:    ptr.String("1"),
			LastUpdatedDateTime: ptr.Time(now),
		}},
		NextToken: ptr.String("LexModelsV2Bot-page-2"),
	}
	page2 := &lexmodelsv2.ListBotsOutput{
		BotSummaries: []lexmodelsv2types.BotSummary{{
			BotId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListBots", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListBots", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LexModelsV2BotLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LexModelsV2Bot)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal(string(lexmodelsv2types.BotStatusAvailable), first.Status)
	a.Equal(string(lexmodelsv2types.BotTypeBot), first.Type)
	a.Equal("test-description", *first.Description)
	a.Equal("1", *first.LatestVersion)
	a.Equal(now, *first.LastUpdatedAt)

	second := resources[1].(*LexModelsV2Bot)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LexModelsV2Bot_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLexModelsV2BotClient)
	resource := LexModelsV2Bot{
		svc:           mockSvc,
		ID:            ptr.String("test-id"),
		Name:          ptr.String("test-name"),
		Status:        string(lexmodelsv2types.BotStatusAvailable),
		Type:          string(lexmodelsv2types.BotTypeBot),
		Description:   ptr.String("test-description"),
		LatestVersion: ptr.String("1"),
		LastUpdatedAt: ptr.Time(now),
	}

	mockSvc.On("DeleteBot", mock.Anything, &lexmodelsv2.DeleteBotInput{
		BotId:                  resource.ID,
		SkipResourceInUseCheck: true,
	}).Return(&lexmodelsv2.DeleteBotOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LexModelsV2Bot_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LexModelsV2Bot{
		ID:            ptr.String("test-id"),
		Name:          ptr.String("test-name"),
		Status:        string(lexmodelsv2types.BotStatusAvailable),
		Type:          string(lexmodelsv2types.BotTypeBot),
		Description:   ptr.String("test-description"),
		LatestVersion: ptr.String("1"),
		LastUpdatedAt: ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal(string(lexmodelsv2types.BotStatusAvailable), props.Get("Status"))
	a.Equal(string(lexmodelsv2types.BotTypeBot), props.Get("Type"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal("1", props.Get("LatestVersion"))
	a.Equal(now.Format(time.RFC3339), props.Get("LastUpdatedAt"))

	a.Equal("test-name", resource.String())
}

func Test_LexModelsV2Bot_Filter(t *testing.T) {
	a := assert.New(t)

	filtered := LexModelsV2Bot{Status: string(lexmodelsv2types.BotStatusDeleting)}
	err := filtered.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "already being deleted")

	kept := LexModelsV2Bot{Status: string(lexmodelsv2types.BotStatusAvailable)}
	a.Nil(kept.Filter())
}
