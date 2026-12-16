package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig"
	arcconfigtypes "github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

// testRoute53RecoveryListerOpts scans the Region that owns the Route 53 Application Recovery
// Controller configuration and readiness resources.
var testRoute53RecoveryListerOpts = &nuke.ListerOpts{
	Region:    &nuke.Region{Name: "us-west-2"},
	AccountID: ptr.String("012345678901"),
	Logger:    logrus.WithField("test", true),
}

type mockRoute53RecoveryControlConfigClient struct {
	mock.Mock
}

func (m *mockRoute53RecoveryControlConfigClient) ListClusters(ctx context.Context,
	params *route53recoverycontrolconfig.ListClustersInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListClustersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.ListClustersOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) ListControlPanels(ctx context.Context,
	params *route53recoverycontrolconfig.ListControlPanelsInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListControlPanelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.ListControlPanelsOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) ListRoutingControls(ctx context.Context,
	params *route53recoverycontrolconfig.ListRoutingControlsInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListRoutingControlsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.ListRoutingControlsOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) ListSafetyRules(ctx context.Context,
	params *route53recoverycontrolconfig.ListSafetyRulesInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListSafetyRulesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.ListSafetyRulesOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) ListTagsForResource(ctx context.Context,
	params *route53recoverycontrolconfig.ListTagsForResourceInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) DeleteCluster(ctx context.Context,
	params *route53recoverycontrolconfig.DeleteClusterInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteClusterOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.DeleteClusterOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) DeleteControlPanel(ctx context.Context,
	params *route53recoverycontrolconfig.DeleteControlPanelInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteControlPanelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.DeleteControlPanelOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) DeleteRoutingControl(ctx context.Context,
	params *route53recoverycontrolconfig.DeleteRoutingControlInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteRoutingControlOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.DeleteRoutingControlOutput), args.Error(1)
}

func (m *mockRoute53RecoveryControlConfigClient) DeleteSafetyRule(ctx context.Context,
	params *route53recoverycontrolconfig.DeleteSafetyRuleInput,
	_ ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteSafetyRuleOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoverycontrolconfig.DeleteSafetyRuleOutput), args.Error(1)
}

func Test_Mock_Route53RecoveryControlConfigCluster_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("ListClusters", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListClustersInput) bool { return in.NextToken == nil })).
		Return(&route53recoverycontrolconfig.ListClustersOutput{
			Clusters: []arcconfigtypes.Cluster{
				{ClusterArn: ptr.String("arn:cluster/one"), Name: ptr.String("one"),
					Status: arcconfigtypes.StatusDeployed, Owner: ptr.String("012345678901")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListClusters", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListClustersInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoverycontrolconfig.ListClustersOutput{
			Clusters: []arcconfigtypes.Cluster{
				{ClusterArn: ptr.String("arn:cluster/two"), Name: ptr.String("two"),
					Status: arcconfigtypes.StatusDeployed, Owner: ptr.String("999999999999")},
			},
		}, nil).Once()
	mockSvc.On("ListTagsForResource", mock.Anything, &route53recoverycontrolconfig.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn:cluster/one"),
	}).Return(&route53recoverycontrolconfig.ListTagsForResourceOutput{Tags: map[string]string{"Env": "test"}}, nil)
	mockSvc.On("ListTagsForResource", mock.Anything, &route53recoverycontrolconfig.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn:cluster/two"),
	}).Return(&route53recoverycontrolconfig.ListTagsForResourceOutput{}, nil)

	lister := Route53RecoveryControlConfigClusterLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*Route53RecoveryControlConfigCluster)
	a.Equal("one", first.String())
	a.Equal("test", first.Tags["Env"])
	a.Nil(first.Filter())

	// A cluster shared from another account is listed but filtered.
	second := resources[1].(*Route53RecoveryControlConfigCluster)
	a.NotNil(second.Filter())
	mockSvc.AssertExpectations(t)
}

// Test_Mock_Route53RecoveryControlConfigCluster_List_OtherRegion verifies that no calls are made
// outside the Region that owns the configuration API, so items are not listed once per Region.
func Test_Mock_Route53RecoveryControlConfigCluster_List_OtherRegion(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	lister := Route53RecoveryControlConfigClusterLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 0)
	mockSvc.AssertNotCalled(t, "ListClusters", mock.Anything, mock.Anything)
}

func Test_Mock_Route53RecoveryControlConfigCluster_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("DeleteCluster", mock.Anything, &route53recoverycontrolconfig.DeleteClusterInput{
		ClusterArn: ptr.String("arn:cluster/one"),
	}).Return(&route53recoverycontrolconfig.DeleteClusterOutput{}, nil)

	r := Route53RecoveryControlConfigCluster{svc: mockSvc, ARN: ptr.String("arn:cluster/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigCluster_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryControlConfigCluster{
		ARN:         ptr.String("arn:cluster/one"),
		Name:        ptr.String("one"),
		Status:      "DEPLOYED",
		NetworkType: "IPV4",
		Owner:       ptr.String("012345678901"),
		Tags:        map[string]string{"Env": "test"},
	}

	props := r.Properties()
	a.Equal("arn:cluster/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("DEPLOYED", props.Get("Status"))
	a.Equal("IPV4", props.Get("NetworkType"))
	a.Equal("012345678901", props.Get("Owner"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("one", r.String())
}

func Test_Mock_Route53RecoveryControlConfigCluster_Filter(t *testing.T) {
	a := assert.New(t)
	account := ptr.String("012345678901")

	a.Nil((&Route53RecoveryControlConfigCluster{accountID: account, Owner: account, Status: "DEPLOYED"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigCluster{accountID: account, Owner: account,
		Status: "PENDING_DELETION"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigCluster{accountID: account, Owner: ptr.String("999999999999"),
		Status: "DEPLOYED"}).Filter())
}
