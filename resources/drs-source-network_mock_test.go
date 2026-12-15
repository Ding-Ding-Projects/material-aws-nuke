package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/drs"
	drstypes "github.com/aws/aws-sdk-go-v2/service/drs/types"
)

type mockDRSSourceNetworkClient struct {
	mock.Mock
}

func (m *mockDRSSourceNetworkClient) DescribeSourceNetworks(ctx context.Context,
	params *drs.DescribeSourceNetworksInput, _ ...func(*drs.Options),
) (*drs.DescribeSourceNetworksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DescribeSourceNetworksOutput), args.Error(1)
}

func (m *mockDRSSourceNetworkClient) DeleteSourceNetwork(ctx context.Context,
	params *drs.DeleteSourceNetworkInput, _ ...func(*drs.Options),
) (*drs.DeleteSourceNetworkOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DeleteSourceNetworkOutput), args.Error(1)
}

func Test_DRSSourceNetwork_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DRSSourceNetwork{
		ID:           ptr.String("dsn-id"),
		ARN:          ptr.String("dsn-arn"),
		SourceVpcID:  ptr.String("dsn-source-vpc-id"),
		SourceRegion: ptr.String("dsn-source-region"),
		Tags:         map[string]string{"dsn-tag": "dsn-tag-value"},
	}

	props := r.Properties()

	a.Equal("dsn-id", props.Get("ID"))
	a.Equal("dsn-arn", props.Get("ARN"))
	a.Equal("dsn-source-vpc-id", props.Get("SourceVpcID"))
	a.Equal("dsn-source-region", props.Get("SourceRegion"))
	a.Equal("dsn-tag-value", props.Get("tag:dsn-tag"))
}

func Test_DRSSourceNetwork_String(t *testing.T) {
	a := assert.New(t)

	r := &DRSSourceNetwork{
		ID: ptr.String("dsn-id-string"),
	}

	a.Equal("dsn-id-string", r.String())
}

func Test_Mock_DRSSourceNetwork_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSSourceNetworkClient)

	r := &DRSSourceNetwork{
		svc: mockSvc,
		ID:  ptr.String("dsn-id-remove"),
	}

	mockSvc.On("DeleteSourceNetwork", mock.Anything, &drs.DeleteSourceNetworkInput{
		SourceNetworkID: ptr.String("dsn-id-remove"),
	}).Return(&drs.DeleteSourceNetworkOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSSourceNetwork_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dsn-tag"
	tagValue := "dsn-tag-value"

	mockSvc := new(mockDRSSourceNetworkClient)

	firstPage := mock.MatchedBy(func(in *drs.DescribeSourceNetworksInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *drs.DescribeSourceNetworksInput) bool {
		return aws.ToString(in.NextToken) == "dsn-page-2"
	})

	page1 := &drs.DescribeSourceNetworksOutput{
		Items: []drstypes.SourceNetwork{
			{
				SourceNetworkID: ptr.String("dsn-id-0"),
				Arn:             ptr.String("dsn-arn-0"),
				SourceVpcID:     ptr.String("dsn-source-vpc-id-0"),
				SourceRegion:    ptr.String("dsn-source-region-0"),
				Tags:            map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("dsn-page-2"),
	}
	mockSvc.On("DescribeSourceNetworks", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &drs.DescribeSourceNetworksOutput{
		Items: []drstypes.SourceNetwork{
			{
				SourceNetworkID: ptr.String("dsn-id-1"),
				Arn:             ptr.String("dsn-arn-1"),
				SourceVpcID:     ptr.String("dsn-source-vpc-id-1"),
				SourceRegion:    ptr.String("dsn-source-region-1"),
				Tags:            map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("DescribeSourceNetworks", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DRSSourceNetworkLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DRSSourceNetwork)
	a.Equal("dsn-id-0", aws.ToString(r.ID))
	a.Equal("dsn-arn-0", aws.ToString(r.ARN))
	a.Equal("dsn-source-vpc-id-0", aws.ToString(r.SourceVpcID))
	a.Equal("dsn-source-region-0", aws.ToString(r.SourceRegion))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DRSSourceNetwork)
	a.Equal("dsn-id-1", aws.ToString(r.ID))
	a.Equal("dsn-arn-1", aws.ToString(r.ARN))
	a.Equal("dsn-source-vpc-id-1", aws.ToString(r.SourceVpcID))
	a.Equal("dsn-source-region-1", aws.ToString(r.SourceRegion))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSSourceNetwork_List_NotInitialized(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSSourceNetworkClient)

	notInitialized := &drstypes.UninitializedAccountException{Message: ptr.String("not initialized")}
	mockSvc.On("DescribeSourceNetworks", mock.Anything, mock.Anything).Return(
		(*drs.DescribeSourceNetworksOutput)(nil), notInitialized).Once()

	lister := DRSSourceNetworkLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Empty(resources)
	mockSvc.AssertExpectations(t)
}
