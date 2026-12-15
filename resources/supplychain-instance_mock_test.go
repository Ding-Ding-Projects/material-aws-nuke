package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/supplychain"
	supplychaintypes "github.com/aws/aws-sdk-go-v2/service/supplychain/types"
)

type mockSupplyChainInstanceClient struct {
	mock.Mock
}

func (m *mockSupplyChainInstanceClient) ListInstances(ctx context.Context, params *supplychain.ListInstancesInput,
	_ ...func(*supplychain.Options)) (*supplychain.ListInstancesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*supplychain.ListInstancesOutput), args.Error(1)
}

func (m *mockSupplyChainInstanceClient) DeleteInstance(ctx context.Context, params *supplychain.DeleteInstanceInput,
	_ ...func(*supplychain.Options)) (*supplychain.DeleteInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*supplychain.DeleteInstanceOutput), args.Error(1)
}

func Test_Mock_SupplyChainInstance_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSupplyChainInstanceClient)

	mockSvc.On("ListInstances", mock.Anything,
		mock.MatchedBy(func(in *supplychain.ListInstancesInput) bool { return in.NextToken == nil })).
		Return(&supplychain.ListInstancesOutput{
			Instances: []supplychaintypes.Instance{
				{InstanceId: ptr.String("id-1"), InstanceName: ptr.String("one"),
					State: supplychaintypes.InstanceStateActive},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListInstances", mock.Anything,
		mock.MatchedBy(func(in *supplychain.ListInstancesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&supplychain.ListInstancesOutput{
			Instances: []supplychaintypes.Instance{
				{InstanceId: ptr.String("id-2"), State: supplychaintypes.InstanceStateDeleting},
			},
		}, nil).Once()

	lister := SupplyChainInstanceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*SupplyChainInstance).String())
	// An instance without a name falls back to its ID.
	a.Equal("id-2", resources[1].(*SupplyChainInstance).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SupplyChainInstance_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSupplyChainInstanceClient)

	mockSvc.On("DeleteInstance", mock.Anything, &supplychain.DeleteInstanceInput{
		InstanceId: ptr.String("id-1"),
	}).Return(&supplychain.DeleteInstanceOutput{}, nil)

	r := SupplyChainInstance{svc: mockSvc, ID: ptr.String("id-1"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SupplyChainInstance_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := SupplyChainInstance{
		ID:           ptr.String("id-1"),
		Name:         ptr.String("one"),
		State:        "Active",
		CreatedTime:  &now,
		WebAppDomain: ptr.String("one.scn.global.on.aws"),
	}

	props := r.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("one", props.Get("Name"))
	a.Equal("Active", props.Get("State"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedTime"))
	a.Equal("one.scn.global.on.aws", props.Get("WebAppDomain"))
	a.Equal("one", r.String())
}

func Test_Mock_SupplyChainInstance_Filter(t *testing.T) {
	a := assert.New(t)

	a.Nil((&SupplyChainInstance{State: "Active"}).Filter())
	a.Nil((&SupplyChainInstance{State: "CreateFailed"}).Filter())
	a.NotNil((&SupplyChainInstance{State: "Deleting"}).Filter())
	a.NotNil((&SupplyChainInstance{State: "Deleted"}).Filter())
}
