package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/vpclattice"
	vpclatticetypes "github.com/aws/aws-sdk-go-v2/service/vpclattice/types"
)

func Test_Mock_VPCLatticeResourceGateway_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("ListResourceGateways", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListResourceGatewaysInput) bool {
			return in.NextToken == nil
		})).Return(&vpclattice.ListResourceGatewaysOutput{
		Items: []vpclatticetypes.ResourceGatewaySummary{{
			Id:   ptr.String("rgw-1"),
			Name: ptr.String("gateway-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListResourceGateways", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListResourceGatewaysInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&vpclattice.ListResourceGatewaysOutput{
		Items: []vpclatticetypes.ResourceGatewaySummary{{
			Id:     ptr.String("rgw-2"),
			Name:   ptr.String("gateway-2"),
			Status: vpclatticetypes.ResourceGatewayStatusDeleteInProgress,
		}},
	}, nil).Once()

	lister := VPCLatticeResourceGatewayLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*VPCLatticeResourceGateway).Filter())
	a.NotNil(resources[1].(*VPCLatticeResourceGateway).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeResourceGateway_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteResourceGateway", mock.Anything, &vpclattice.DeleteResourceGatewayInput{
		ResourceGatewayIdentifier: ptr.String("rgw-1"),
	}).Return(&vpclattice.DeleteResourceGatewayOutput{}, nil).Once()

	r := VPCLatticeResourceGateway{svc: mockSvc, ID: ptr.String("rgw-1"), Name: ptr.String("gateway-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeResourceGateway_Properties(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeResourceGateway{
		ID:     ptr.String("rgw-1"),
		Name:   ptr.String("gateway-1"),
		Status: "ACTIVE",
		VpcID:  ptr.String("vpc-1"),
	}

	props := r.Properties()
	a.Equal("rgw-1", props.Get("ID"))
	a.Equal("gateway-1", props.Get("Name"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("vpc-1", props.Get("VpcID"))
	a.Equal("gateway-1", r.String())
}
