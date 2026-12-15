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

func Test_Mock_DirectConnectVirtualInterface_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DescribeVirtualInterfaces", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeVirtualInterfacesInput) bool {
			return in.NextToken == nil
		})).Return(&directconnect.DescribeVirtualInterfacesOutput{
		VirtualInterfaces: []directconnecttypes.VirtualInterface{{
			VirtualInterfaceId:    ptr.String("dxvif-1"),
			VirtualInterfaceType:  ptr.String("private"),
			VirtualInterfaceState: directconnecttypes.VirtualInterfaceStateAvailable,
			Vlan:                  101,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("DescribeVirtualInterfaces", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeVirtualInterfacesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&directconnect.DescribeVirtualInterfacesOutput{
		VirtualInterfaces: []directconnecttypes.VirtualInterface{{
			VirtualInterfaceId:    ptr.String("dxvif-2"),
			VirtualInterfaceState: directconnecttypes.VirtualInterfaceStateDeleting,
		}},
	}, nil).Once()

	lister := DirectConnectVirtualInterfaceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*DirectConnectVirtualInterface).Filter())
	a.Equal(int32(101), resources[0].(*DirectConnectVirtualInterface).Vlan)
	a.NotNil(resources[1].(*DirectConnectVirtualInterface).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DirectConnectVirtualInterface_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DeleteVirtualInterface", mock.Anything, &directconnect.DeleteVirtualInterfaceInput{
		VirtualInterfaceId: ptr.String("dxvif-1"),
	}).Return(&directconnect.DeleteVirtualInterfaceOutput{}, nil).Once()

	r := DirectConnectVirtualInterface{svc: mockSvc, ID: ptr.String("dxvif-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DirectConnectVirtualInterface_Properties(t *testing.T) {
	a := assert.New(t)

	r := DirectConnectVirtualInterface{
		ID:                     ptr.String("dxvif-1"),
		Name:                   ptr.String("to-vpc"),
		Type:                   ptr.String("transit"),
		State:                  "available",
		ConnectionID:           ptr.String("dxcon-1"),
		DirectConnectGatewayID: ptr.String("dxgw-1"),
		Vlan:                   200,
	}

	props := r.Properties()
	a.Equal("dxvif-1", props.Get("ID"))
	a.Equal("transit", props.Get("Type"))
	a.Equal("dxcon-1", props.Get("ConnectionID"))
	a.Equal("dxgw-1", props.Get("DirectConnectGatewayID"))
	a.Equal("200", props.Get("Vlan"))
	a.Equal("dxvif-1", r.String())
}
