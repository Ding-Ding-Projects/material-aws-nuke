package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/directconnect"
	directconnecttypes "github.com/aws/aws-sdk-go-v2/service/directconnect/types"
)

func Test_Mock_DirectConnectLag_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DescribeLags", mock.Anything, mock.MatchedBy(func(in *directconnect.DescribeLagsInput) bool {
		return in.NextToken == nil
	})).Return(&directconnect.DescribeLagsOutput{
		Lags: []directconnecttypes.Lag{{
			LagId:               ptr.String("dxlag-1"),
			LagState:            directconnecttypes.LagStateAvailable,
			NumberOfConnections: 2,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("DescribeLags", mock.Anything, mock.MatchedBy(func(in *directconnect.DescribeLagsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&directconnect.DescribeLagsOutput{
		Lags: []directconnecttypes.Lag{{
			LagId:    ptr.String("dxlag-2"),
			LagState: directconnecttypes.LagStateDeleted,
		}},
	}, nil).Once()

	lister := DirectConnectLagLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*DirectConnectLag).Filter())
	a.NotNil(resources[1].(*DirectConnectLag).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DirectConnectLag_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DeleteLag", mock.Anything, &directconnect.DeleteLagInput{
		LagId: ptr.String("dxlag-1"),
	}).Return(&directconnect.DeleteLagOutput{}, nil).Once()

	r := DirectConnectLag{svc: mockSvc, ID: ptr.String("dxlag-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DirectConnectLag_Properties(t *testing.T) {
	a := assert.New(t)

	r := DirectConnectLag{
		ID:                  ptr.String("dxlag-1"),
		Name:                ptr.String("bundle"),
		State:               "available",
		ConnectionBandwidth: ptr.String("10Gbps"),
		NumberOfConnections: 2,
	}

	props := r.Properties()
	a.Equal("dxlag-1", props.Get("ID"))
	a.Equal("bundle", props.Get("Name"))
	a.Equal("10Gbps", props.Get("ConnectionBandwidth"))
	a.Equal("2", props.Get("NumberOfConnections"))
	a.Equal("dxlag-1", r.String())
}
