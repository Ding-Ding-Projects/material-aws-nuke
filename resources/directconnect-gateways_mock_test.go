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

func expectDirectConnectGateways(mockSvc *mockDirectConnectClient) {
	mockSvc.On("DescribeDirectConnectGateways", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeDirectConnectGatewaysInput) bool {
			return in.NextToken == nil
		})).Return(&directconnect.DescribeDirectConnectGatewaysOutput{
		DirectConnectGateways: []directconnecttypes.DirectConnectGateway{{
			DirectConnectGatewayId:    ptr.String("dxgw-1"),
			DirectConnectGatewayName:  ptr.String("core"),
			DirectConnectGatewayState: directconnecttypes.DirectConnectGatewayStateAvailable,
			OwnerAccount:              ptr.String("012345678901"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("DescribeDirectConnectGateways", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeDirectConnectGatewaysInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&directconnect.DescribeDirectConnectGatewaysOutput{
		DirectConnectGateways: []directconnecttypes.DirectConnectGateway{{
			DirectConnectGatewayId:    ptr.String("dxgw-2"),
			DirectConnectGatewayState: directconnecttypes.DirectConnectGatewayStateAvailable,
			OwnerAccount:              ptr.String("999999999999"),
		}},
	}, nil).Once()
}

func Test_Mock_DirectConnectGateway_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)
	expectDirectConnectGateways(mockSvc)

	lister := DirectConnectGatewayLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*DirectConnectGateway).Filter())
	a.Equal("core", resources[0].(*DirectConnectGateway).String())
	a.NotNil(resources[1].(*DirectConnectGateway).Filter())
	a.Equal("dxgw-2", resources[1].(*DirectConnectGateway).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DirectConnectGateway_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DeleteDirectConnectGateway", mock.Anything, &directconnect.DeleteDirectConnectGatewayInput{
		DirectConnectGatewayId: ptr.String("dxgw-1"),
	}).Return(&directconnect.DeleteDirectConnectGatewayOutput{}, nil).Once()

	r := DirectConnectGateway{svc: mockSvc, ID: ptr.String("dxgw-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DirectConnectGateway_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := DirectConnectGateway{
		ID:            ptr.String("dxgw-1"),
		Name:          ptr.String("core"),
		State:         "deleting",
		AmazonSideAsn: ptr.Int64(64512),
		OwnerAccount:  ptr.String("012345678901"),
		Tags:          map[string]string{"Environment": "test"},
		accountID:     "012345678901",
	}

	props := r.Properties()
	a.Equal("dxgw-1", props.Get("ID"))
	a.Equal("64512", props.Get("AmazonSideAsn"))
	a.Equal("012345678901", props.Get("OwnerAccount"))
	a.Equal("test", props.Get("tag:Environment"))
	a.NotNil(r.Filter())

	r.State = "available"
	a.Nil(r.Filter())
}
