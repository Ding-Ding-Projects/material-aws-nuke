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

type mockDataExchangeDataGrantClient struct {
	mock.Mock
}

func (m *mockDataExchangeDataGrantClient) ListDataGrants(ctx context.Context,
	params *dataexchange.ListDataGrantsInput, _ ...func(*dataexchange.Options),
) (*dataexchange.ListDataGrantsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.ListDataGrantsOutput), args.Error(1)
}

func (m *mockDataExchangeDataGrantClient) ListTagsForResource(ctx context.Context,
	params *dataexchange.ListTagsForResourceInput, _ ...func(*dataexchange.Options),
) (*dataexchange.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockDataExchangeDataGrantClient) DeleteDataGrant(ctx context.Context,
	params *dataexchange.DeleteDataGrantInput, _ ...func(*dataexchange.Options),
) (*dataexchange.DeleteDataGrantOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.DeleteDataGrantOutput), args.Error(1)
}

func Test_DataExchangeDataGrant_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DataExchangeDataGrant{
		ID:                ptr.String("dedg-id"),
		ARN:               ptr.String("dedg-arn"),
		Name:              ptr.String("dedg-name"),
		DataSetID:         ptr.String("dedg-data-set-id"),
		ReceiverPrincipal: ptr.String("dedg-receiver-principal"),
		AcceptanceState:   "dedg-acceptance-state",
		CreatedAt:         &now,
		Tags:              map[string]string{"dedg-tag": "dedg-tag-value"},
	}

	props := r.Properties()

	a.Equal("dedg-id", props.Get("ID"))
	a.Equal("dedg-arn", props.Get("ARN"))
	a.Equal("dedg-name", props.Get("Name"))
	a.Equal("dedg-data-set-id", props.Get("DataSetID"))
	a.Equal("dedg-receiver-principal", props.Get("ReceiverPrincipal"))
	a.Equal("dedg-acceptance-state", props.Get("AcceptanceState"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("dedg-tag-value", props.Get("tag:dedg-tag"))
}

func Test_DataExchangeDataGrant_String(t *testing.T) {
	a := assert.New(t)

	r := &DataExchangeDataGrant{
		Name: ptr.String("dedg-name-string"),
	}

	a.Equal("dedg-name-string", r.String())
}

func Test_Mock_DataExchangeDataGrant_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDataExchangeDataGrantClient)

	r := &DataExchangeDataGrant{
		svc: mockSvc,
		ID:  ptr.String("dedg-id-remove"),
	}

	mockSvc.On("DeleteDataGrant", mock.Anything, &dataexchange.DeleteDataGrantInput{
		DataGrantId: ptr.String("dedg-id-remove"),
	}).Return(&dataexchange.DeleteDataGrantOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataExchangeDataGrant_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dedg-tag"
	tagValue := "dedg-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDataExchangeDataGrantClient)

	firstPage := mock.MatchedBy(func(in *dataexchange.ListDataGrantsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *dataexchange.ListDataGrantsInput) bool {
		return aws.ToString(in.NextToken) == "dedg-page-2"
	})

	page1 := &dataexchange.ListDataGrantsOutput{
		DataGrantSummaries: []dataexchangetypes.DataGrantSummaryEntry{
			{
				Id:                ptr.String("dedg-id-0"),
				Arn:               ptr.String("dedg-arn-0"),
				Name:              ptr.String("dedg-name-0"),
				DataSetId:         ptr.String("dedg-data-set-id-0"),
				ReceiverPrincipal: ptr.String("dedg-receiver-principal-0"),
				AcceptanceState:   "dedg-acceptance-state-0",
				CreatedAt:         &now,
			},
		},
		NextToken: ptr.String("dedg-page-2"),
	}
	mockSvc.On("ListDataGrants", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &dataexchange.ListDataGrantsOutput{
		DataGrantSummaries: []dataexchangetypes.DataGrantSummaryEntry{
			{
				Id:                ptr.String("dedg-id-1"),
				Arn:               ptr.String("dedg-arn-1"),
				Name:              ptr.String("dedg-name-1"),
				DataSetId:         ptr.String("dedg-data-set-id-1"),
				ReceiverPrincipal: ptr.String("dedg-receiver-principal-1"),
				AcceptanceState:   "dedg-acceptance-state-1",
				CreatedAt:         &now,
			},
		},
	}
	mockSvc.On("ListDataGrants", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&dataexchange.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := DataExchangeDataGrantLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DataExchangeDataGrant)
	a.Equal("dedg-id-0", aws.ToString(r.ID))
	a.Equal("dedg-arn-0", aws.ToString(r.ARN))
	a.Equal("dedg-name-0", aws.ToString(r.Name))
	a.Equal("dedg-data-set-id-0", aws.ToString(r.DataSetID))
	a.Equal("dedg-receiver-principal-0", aws.ToString(r.ReceiverPrincipal))
	a.Equal("dedg-acceptance-state-0", r.AcceptanceState)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DataExchangeDataGrant)
	a.Equal("dedg-id-1", aws.ToString(r.ID))
	a.Equal("dedg-arn-1", aws.ToString(r.ARN))
	a.Equal("dedg-name-1", aws.ToString(r.Name))
	a.Equal("dedg-data-set-id-1", aws.ToString(r.DataSetID))
	a.Equal("dedg-receiver-principal-1", aws.ToString(r.ReceiverPrincipal))
	a.Equal("dedg-acceptance-state-1", r.AcceptanceState)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
