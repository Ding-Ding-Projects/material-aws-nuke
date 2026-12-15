package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dataexchange"
	dataexchangetypes "github.com/aws/aws-sdk-go-v2/service/dataexchange/types"
)

type mockDataExchangeEventActionClient struct {
	mock.Mock
}

func (m *mockDataExchangeEventActionClient) ListEventActions(ctx context.Context,
	params *dataexchange.ListEventActionsInput, _ ...func(*dataexchange.Options),
) (*dataexchange.ListEventActionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.ListEventActionsOutput), args.Error(1)
}

func (m *mockDataExchangeEventActionClient) ListTagsForResource(ctx context.Context,
	params *dataexchange.ListTagsForResourceInput, _ ...func(*dataexchange.Options),
) (*dataexchange.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockDataExchangeEventActionClient) DeleteEventAction(ctx context.Context,
	params *dataexchange.DeleteEventActionInput, _ ...func(*dataexchange.Options),
) (*dataexchange.DeleteEventActionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.DeleteEventActionOutput), args.Error(1)
}

func Test_DataExchangeEventAction_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DataExchangeEventAction{
		ID:        ptr.String("deea-id"),
		ARN:       ptr.String("deea-arn"),
		CreatedAt: &now,
		Tags:      map[string]string{"deea-tag": "deea-tag-value"},
	}

	props := r.Properties()

	a.Equal("deea-id", props.Get("ID"))
	a.Equal("deea-arn", props.Get("ARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("deea-tag-value", props.Get("tag:deea-tag"))
}

func Test_DataExchangeEventAction_String(t *testing.T) {
	a := assert.New(t)

	r := &DataExchangeEventAction{
		ID: ptr.String("deea-id-string"),
	}

	a.Equal("deea-id-string", r.String())
}

func Test_Mock_DataExchangeEventAction_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDataExchangeEventActionClient)

	r := &DataExchangeEventAction{
		svc: mockSvc,
		ID:  ptr.String("deea-id-remove"),
	}

	mockSvc.On("DeleteEventAction", mock.Anything, &dataexchange.DeleteEventActionInput{
		EventActionId: ptr.String("deea-id-remove"),
	}).Return(&dataexchange.DeleteEventActionOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataExchangeEventAction_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "deea-tag"
	tagValue := "deea-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDataExchangeEventActionClient)

	firstPage := mock.MatchedBy(func(in *dataexchange.ListEventActionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *dataexchange.ListEventActionsInput) bool {
		return aws.ToString(in.NextToken) == "deea-page-2"
	})

	page1 := &dataexchange.ListEventActionsOutput{
		EventActions: []dataexchangetypes.EventActionEntry{
			{
				Id:        ptr.String("deea-id-0"),
				Arn:       ptr.String("deea-arn-0"),
				CreatedAt: &now,
			},
		},
		NextToken: ptr.String("deea-page-2"),
	}
	mockSvc.On("ListEventActions", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &dataexchange.ListEventActionsOutput{
		EventActions: []dataexchangetypes.EventActionEntry{
			{
				Id:        ptr.String("deea-id-1"),
				Arn:       ptr.String("deea-arn-1"),
				CreatedAt: &now,
			},
		},
	}
	mockSvc.On("ListEventActions", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&dataexchange.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := DataExchangeEventActionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DataExchangeEventAction)
	a.Equal("deea-id-0", aws.ToString(r.ID))
	a.Equal("deea-arn-0", aws.ToString(r.ARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DataExchangeEventAction)
	a.Equal("deea-id-1", aws.ToString(r.ID))
	a.Equal("deea-arn-1", aws.ToString(r.ARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
