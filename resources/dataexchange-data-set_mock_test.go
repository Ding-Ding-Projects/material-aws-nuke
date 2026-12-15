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

type mockDataExchangeDataSetClient struct {
	mock.Mock
}

func (m *mockDataExchangeDataSetClient) ListDataSets(ctx context.Context,
	params *dataexchange.ListDataSetsInput, _ ...func(*dataexchange.Options),
) (*dataexchange.ListDataSetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.ListDataSetsOutput), args.Error(1)
}

func (m *mockDataExchangeDataSetClient) ListTagsForResource(ctx context.Context,
	params *dataexchange.ListTagsForResourceInput, _ ...func(*dataexchange.Options),
) (*dataexchange.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockDataExchangeDataSetClient) DeleteDataSet(ctx context.Context,
	params *dataexchange.DeleteDataSetInput, _ ...func(*dataexchange.Options),
) (*dataexchange.DeleteDataSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dataexchange.DeleteDataSetOutput), args.Error(1)
}

func Test_DataExchangeDataSet_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DataExchangeDataSet{
		ID:        ptr.String("deds-id"),
		ARN:       ptr.String("deds-arn"),
		Name:      ptr.String("deds-name"),
		Origin:    "deds-origin",
		AssetType: "deds-asset-type",
		CreatedAt: &now,
		Tags:      map[string]string{"deds-tag": "deds-tag-value"},
	}

	props := r.Properties()

	a.Equal("deds-id", props.Get("ID"))
	a.Equal("deds-arn", props.Get("ARN"))
	a.Equal("deds-name", props.Get("Name"))
	a.Equal("deds-origin", props.Get("Origin"))
	a.Equal("deds-asset-type", props.Get("AssetType"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("deds-tag-value", props.Get("tag:deds-tag"))
}

func Test_DataExchangeDataSet_String(t *testing.T) {
	a := assert.New(t)

	r := &DataExchangeDataSet{
		Name: ptr.String("deds-name-string"),
	}

	a.Equal("deds-name-string", r.String())
}

func Test_DataExchangeDataSet_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &DataExchangeDataSet{
		Origin: string(dataexchangetypes.OriginOwned),
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_DataExchangeDataSet_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &DataExchangeDataSet{
		Origin: string(dataexchangetypes.OriginEntitled),
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "entitled")
}

func Test_Mock_DataExchangeDataSet_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDataExchangeDataSetClient)

	r := &DataExchangeDataSet{
		svc: mockSvc,
		ID:  ptr.String("deds-id-remove"),
	}

	mockSvc.On("DeleteDataSet", mock.Anything, &dataexchange.DeleteDataSetInput{
		DataSetId: ptr.String("deds-id-remove"),
	}).Return(&dataexchange.DeleteDataSetOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataExchangeDataSet_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "deds-tag"
	tagValue := "deds-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDataExchangeDataSetClient)

	firstPage := mock.MatchedBy(func(in *dataexchange.ListDataSetsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *dataexchange.ListDataSetsInput) bool {
		return aws.ToString(in.NextToken) == "deds-page-2"
	})

	page1 := &dataexchange.ListDataSetsOutput{
		DataSets: []dataexchangetypes.DataSetEntry{
			{
				Id:        ptr.String("deds-id-0"),
				Arn:       ptr.String("deds-arn-0"),
				Name:      ptr.String("deds-name-0"),
				Origin:    "deds-origin-0",
				AssetType: "deds-asset-type-0",
				CreatedAt: &now,
			},
		},
		NextToken: ptr.String("deds-page-2"),
	}
	mockSvc.On("ListDataSets", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &dataexchange.ListDataSetsOutput{
		DataSets: []dataexchangetypes.DataSetEntry{
			{
				Id:        ptr.String("deds-id-1"),
				Arn:       ptr.String("deds-arn-1"),
				Name:      ptr.String("deds-name-1"),
				Origin:    "deds-origin-1",
				AssetType: "deds-asset-type-1",
				CreatedAt: &now,
			},
		},
	}
	mockSvc.On("ListDataSets", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&dataexchange.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := DataExchangeDataSetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DataExchangeDataSet)
	a.Equal("deds-id-0", aws.ToString(r.ID))
	a.Equal("deds-arn-0", aws.ToString(r.ARN))
	a.Equal("deds-name-0", aws.ToString(r.Name))
	a.Equal("deds-origin-0", r.Origin)
	a.Equal("deds-asset-type-0", r.AssetType)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DataExchangeDataSet)
	a.Equal("deds-id-1", aws.ToString(r.ID))
	a.Equal("deds-arn-1", aws.ToString(r.ARN))
	a.Equal("deds-name-1", aws.ToString(r.Name))
	a.Equal("deds-origin-1", r.Origin)
	a.Equal("deds-asset-type-1", r.AssetType)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
