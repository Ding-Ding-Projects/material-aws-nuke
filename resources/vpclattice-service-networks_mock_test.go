package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/vpclattice"
	vpclatticetypes "github.com/aws/aws-sdk-go-v2/service/vpclattice/types"
)

// mockVPCLatticeClient implements every VPC Lattice client interface used by the VPC Lattice resources.
type mockVPCLatticeClient struct {
	mock.Mock
}

func (m *mockVPCLatticeClient) ListServiceNetworks(ctx context.Context, params *vpclattice.ListServiceNetworksInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListServiceNetworksOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteServiceNetwork(ctx context.Context, params *vpclattice.DeleteServiceNetworkInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteServiceNetworkOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListServices(ctx context.Context, params *vpclattice.ListServicesInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListServicesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListServicesOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteService(ctx context.Context, params *vpclattice.DeleteServiceInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteServiceOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListTargetGroups(ctx context.Context, params *vpclattice.ListTargetGroupsInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListTargetGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListTargetGroupsOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteTargetGroup(ctx context.Context, params *vpclattice.DeleteTargetGroupInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteTargetGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteTargetGroupOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListServiceNetworkServiceAssociations(
	ctx context.Context, params *vpclattice.ListServiceNetworkServiceAssociationsInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworkServiceAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListServiceNetworkServiceAssociationsOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteServiceNetworkServiceAssociation(
	ctx context.Context, params *vpclattice.DeleteServiceNetworkServiceAssociationInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkServiceAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteServiceNetworkServiceAssociationOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListServiceNetworkVpcAssociations(
	ctx context.Context, params *vpclattice.ListServiceNetworkVpcAssociationsInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworkVpcAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListServiceNetworkVpcAssociationsOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteServiceNetworkVpcAssociation(
	ctx context.Context, params *vpclattice.DeleteServiceNetworkVpcAssociationInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkVpcAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteServiceNetworkVpcAssociationOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListServiceNetworkResourceAssociations(
	ctx context.Context, params *vpclattice.ListServiceNetworkResourceAssociationsInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworkResourceAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListServiceNetworkResourceAssociationsOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteServiceNetworkResourceAssociation(
	ctx context.Context, params *vpclattice.DeleteServiceNetworkResourceAssociationInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkResourceAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteServiceNetworkResourceAssociationOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListResourceConfigurations(ctx context.Context, params *vpclattice.ListResourceConfigurationsInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListResourceConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListResourceConfigurationsOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteResourceConfiguration(ctx context.Context, params *vpclattice.DeleteResourceConfigurationInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteResourceConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteResourceConfigurationOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) ListResourceGateways(ctx context.Context, params *vpclattice.ListResourceGatewaysInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.ListResourceGatewaysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.ListResourceGatewaysOutput), args.Error(1)
}

func (m *mockVPCLatticeClient) DeleteResourceGateway(ctx context.Context, params *vpclattice.DeleteResourceGatewayInput,
	_ ...func(*vpclattice.Options)) (*vpclattice.DeleteResourceGatewayOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*vpclattice.DeleteResourceGatewayOutput), args.Error(1)
}

// expectVPCLatticeServiceNetworks registers a two-page ListServiceNetworks response.
func expectVPCLatticeServiceNetworks(mockSvc *mockVPCLatticeClient) {
	mockSvc.On("ListServiceNetworks", mock.Anything, mock.MatchedBy(func(in *vpclattice.ListServiceNetworksInput) bool {
		return in.NextToken == nil
	})).Return(&vpclattice.ListServiceNetworksOutput{
		Items: []vpclatticetypes.ServiceNetworkSummary{{
			Id:   ptr.String("sn-1"),
			Name: ptr.String("network-1"),
			Arn:  ptr.String("arn:aws:vpc-lattice:us-east-2:012345678901:servicenetwork/sn-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListServiceNetworks", mock.Anything, mock.MatchedBy(func(in *vpclattice.ListServiceNetworksInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&vpclattice.ListServiceNetworksOutput{
		Items: []vpclatticetypes.ServiceNetworkSummary{{
			Id:   ptr.String("sn-2"),
			Name: ptr.String("network-2"),
			Arn:  ptr.String("arn:aws:vpc-lattice:us-east-2:999999999999:servicenetwork/sn-2"),
		}},
	}, nil).Once()
}

func Test_Mock_VPCLatticeServiceNetwork_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)
	expectVPCLatticeServiceNetworks(mockSvc)

	lister := VPCLatticeServiceNetworkLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	owned := resources[0].(*VPCLatticeServiceNetwork)
	a.Equal("sn-1", *owned.ID)
	a.Equal("012345678901", owned.OwnerAccountID)
	a.Nil(owned.Filter())

	shared := resources[1].(*VPCLatticeServiceNetwork)
	a.Equal("999999999999", shared.OwnerAccountID)
	a.NotNil(shared.Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeServiceNetwork_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteServiceNetwork", mock.Anything, &vpclattice.DeleteServiceNetworkInput{
		ServiceNetworkIdentifier: ptr.String("sn-1"),
	}).Return(&vpclattice.DeleteServiceNetworkOutput{}, nil).Once()

	r := VPCLatticeServiceNetwork{svc: mockSvc, ID: ptr.String("sn-1"), Name: ptr.String("network-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeServiceNetwork_Properties(t *testing.T) {
	a := assert.New(t)
	createdAt := time.Now()

	r := VPCLatticeServiceNetwork{
		ID:             ptr.String("sn-1"),
		Name:           ptr.String("network-1"),
		ARN:            ptr.String("arn:aws:vpc-lattice:us-east-2:012345678901:servicenetwork/sn-1"),
		OwnerAccountID: "012345678901",
		CreatedAt:      &createdAt,
	}

	props := r.Properties()
	a.Equal("sn-1", props.Get("ID"))
	a.Equal("network-1", props.Get("Name"))
	a.Equal("012345678901", props.Get("OwnerAccountID"))
	a.Equal(createdAt.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("network-1", r.String())
}
