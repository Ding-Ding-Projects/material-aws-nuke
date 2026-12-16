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

// mockDirectConnectClient implements the client interfaces of the Direct Connect resources.
type mockDirectConnectClient struct {
	mock.Mock
}

func (m *mockDirectConnectClient) DescribeConnections(ctx context.Context, params *directconnect.DescribeConnectionsInput,
	_ ...func(*directconnect.Options)) (*directconnect.DescribeConnectionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DescribeConnectionsOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DeleteConnection(ctx context.Context, params *directconnect.DeleteConnectionInput,
	_ ...func(*directconnect.Options)) (*directconnect.DeleteConnectionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DeleteConnectionOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DescribeVirtualInterfaces(ctx context.Context, params *directconnect.DescribeVirtualInterfacesInput,
	_ ...func(*directconnect.Options)) (*directconnect.DescribeVirtualInterfacesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DescribeVirtualInterfacesOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DeleteVirtualInterface(ctx context.Context, params *directconnect.DeleteVirtualInterfaceInput,
	_ ...func(*directconnect.Options)) (*directconnect.DeleteVirtualInterfaceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DeleteVirtualInterfaceOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DescribeLags(ctx context.Context, params *directconnect.DescribeLagsInput,
	_ ...func(*directconnect.Options)) (*directconnect.DescribeLagsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DescribeLagsOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DeleteLag(ctx context.Context, params *directconnect.DeleteLagInput,
	_ ...func(*directconnect.Options)) (*directconnect.DeleteLagOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DeleteLagOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DescribeDirectConnectGateways(
	ctx context.Context, params *directconnect.DescribeDirectConnectGatewaysInput,
	_ ...func(*directconnect.Options)) (*directconnect.DescribeDirectConnectGatewaysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DescribeDirectConnectGatewaysOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DeleteDirectConnectGateway(ctx context.Context, params *directconnect.DeleteDirectConnectGatewayInput,
	_ ...func(*directconnect.Options)) (*directconnect.DeleteDirectConnectGatewayOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DeleteDirectConnectGatewayOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DescribeDirectConnectGatewayAssociations(
	ctx context.Context, params *directconnect.DescribeDirectConnectGatewayAssociationsInput,
	_ ...func(*directconnect.Options)) (*directconnect.DescribeDirectConnectGatewayAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DescribeDirectConnectGatewayAssociationsOutput), args.Error(1)
}

func (m *mockDirectConnectClient) DeleteDirectConnectGatewayAssociation(
	ctx context.Context, params *directconnect.DeleteDirectConnectGatewayAssociationInput,
	_ ...func(*directconnect.Options)) (*directconnect.DeleteDirectConnectGatewayAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*directconnect.DeleteDirectConnectGatewayAssociationOutput), args.Error(1)
}

func Test_Mock_DirectConnectConnection_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DescribeConnections", mock.Anything, mock.MatchedBy(func(in *directconnect.DescribeConnectionsInput) bool {
		return in.NextToken == nil
	})).Return(&directconnect.DescribeConnectionsOutput{
		Connections: []directconnecttypes.Connection{{
			ConnectionId:    ptr.String("dxcon-1"),
			ConnectionName:  ptr.String("primary"),
			ConnectionState: directconnecttypes.ConnectionStateAvailable,
			Bandwidth:       ptr.String("1Gbps"),
			Tags:            []directconnecttypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("DescribeConnections", mock.Anything, mock.MatchedBy(func(in *directconnect.DescribeConnectionsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&directconnect.DescribeConnectionsOutput{
		Connections: []directconnecttypes.Connection{{
			ConnectionId:    ptr.String("dxcon-2"),
			ConnectionState: directconnecttypes.ConnectionStateDeleted,
		}},
	}, nil).Once()

	lister := DirectConnectConnectionLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*DirectConnectConnection)
	a.Equal("test", first.Tags["Environment"])
	a.Nil(first.Filter())
	a.NotNil(resources[1].(*DirectConnectConnection).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DirectConnectConnection_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DeleteConnection", mock.Anything, &directconnect.DeleteConnectionInput{
		ConnectionId: ptr.String("dxcon-1"),
	}).Return(&directconnect.DeleteConnectionOutput{}, nil).Once()

	r := DirectConnectConnection{svc: mockSvc, ID: ptr.String("dxcon-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DirectConnectConnection_Properties(t *testing.T) {
	a := assert.New(t)

	r := DirectConnectConnection{
		ID:        ptr.String("dxcon-1"),
		Name:      ptr.String("primary"),
		State:     "available",
		Bandwidth: ptr.String("10Gbps"),
		Location:  ptr.String("EqDC2"),
		LagID:     ptr.String("dxlag-1"),
		Tags:      map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("dxcon-1", props.Get("ID"))
	a.Equal("primary", props.Get("Name"))
	a.Equal("available", props.Get("State"))
	a.Equal("10Gbps", props.Get("Bandwidth"))
	a.Equal("dxlag-1", props.Get("LagID"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("dxcon-1", r.String())
}

func Test_DirectConnectTags(t *testing.T) {
	a := assert.New(t)

	a.Nil(directConnectTags(nil))
	a.Equal(map[string]string{"a": "1", "b": ""}, directConnectTags([]directconnecttypes.Tag{
		{Key: ptr.String("a"), Value: ptr.String("1")},
		{Key: ptr.String("b")},
	}))
}
