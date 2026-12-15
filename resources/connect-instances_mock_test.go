package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/connect"
	connecttypes "github.com/aws/aws-sdk-go-v2/service/connect/types"
)

type mockConnectInstanceClient struct {
	mock.Mock
}

func (m *mockConnectInstanceClient) ListInstances(ctx context.Context, params *connect.ListInstancesInput,
	_ ...func(*connect.Options)) (*connect.ListInstancesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*connect.ListInstancesOutput), args.Error(1)
}

func (m *mockConnectInstanceClient) DeleteInstance(ctx context.Context, params *connect.DeleteInstanceInput,
	_ ...func(*connect.Options)) (*connect.DeleteInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*connect.DeleteInstanceOutput), args.Error(1)
}

func Test_Mock_ConnectInstance_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockConnectInstanceClient)

	mockSvc.On("ListInstances", mock.Anything, mock.MatchedBy(func(in *connect.ListInstancesInput) bool {
		return in.NextToken == nil
	})).Return(&connect.ListInstancesOutput{
		InstanceSummaryList: []connecttypes.InstanceSummary{{
			Id:             ptr.String("inst-1"),
			InstanceAlias:  ptr.String("support"),
			InstanceStatus: connecttypes.InstanceStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListInstances", mock.Anything, mock.MatchedBy(func(in *connect.ListInstancesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&connect.ListInstancesOutput{
		InstanceSummaryList: []connecttypes.InstanceSummary{{
			Id:                     ptr.String("inst-2"),
			IdentityManagementType: connecttypes.DirectoryTypeSaml,
		}},
	}, nil).Once()

	lister := ConnectInstanceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("support", resources[0].(*ConnectInstance).String())
	a.Equal("inst-2", resources[1].(*ConnectInstance).String())
	a.Equal("SAML", resources[1].(*ConnectInstance).IdentityManagementType)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ConnectInstance_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockConnectInstanceClient)

	mockSvc.On("DeleteInstance", mock.Anything, &connect.DeleteInstanceInput{
		InstanceId: ptr.String("inst-1"),
	}).Return(&connect.DeleteInstanceOutput{}, nil).Once()

	r := ConnectInstance{svc: mockSvc, ID: ptr.String("inst-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ConnectInstance_Properties(t *testing.T) {
	a := assert.New(t)
	created := time.Now()

	r := ConnectInstance{
		ID:                     ptr.String("inst-1"),
		ARN:                    ptr.String("arn:aws:connect:us-east-2:012345678901:instance/inst-1"),
		Alias:                  ptr.String("support"),
		Status:                 "ACTIVE",
		IdentityManagementType: "CONNECT_MANAGED",
		CreatedTime:            &created,
	}

	props := r.Properties()
	a.Equal("inst-1", props.Get("ID"))
	a.Equal("support", props.Get("Alias"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("CONNECT_MANAGED", props.Get("IdentityManagementType"))
	a.Equal(created.Format(time.RFC3339), props.Get("CreatedTime"))
	a.Equal("support", r.String())
}
