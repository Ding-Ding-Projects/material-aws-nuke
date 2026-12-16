package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig"
	arcconfigtypes "github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig/types"
)

func Test_Mock_Route53RecoveryControlConfigControlPanel_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("ListControlPanels", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListControlPanelsInput) bool { return in.NextToken == nil })).
		Return(&route53recoverycontrolconfig.ListControlPanelsOutput{
			ControlPanels: []arcconfigtypes.ControlPanel{
				{ControlPanelArn: ptr.String("arn:panel/default"), Name: ptr.String("DefaultControlPanel"),
					ClusterArn: ptr.String("arn:cluster/one"), DefaultControlPanel: ptr.Bool(true),
					Status: arcconfigtypes.StatusDeployed},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListControlPanels", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListControlPanelsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoverycontrolconfig.ListControlPanelsOutput{
			ControlPanels: []arcconfigtypes.ControlPanel{
				{ControlPanelArn: ptr.String("arn:panel/custom"), Name: ptr.String("custom"),
					ClusterArn: ptr.String("arn:cluster/one"), DefaultControlPanel: ptr.Bool(false),
					Status: arcconfigtypes.StatusDeployed, RoutingControlCount: ptr.Int32(2)},
			},
		}, nil).Once()
	// Tags are only read for custom control panels.
	mockSvc.On("ListTagsForResource", mock.Anything, &route53recoverycontrolconfig.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn:panel/custom"),
	}).Return(&route53recoverycontrolconfig.ListTagsForResourceOutput{Tags: map[string]string{"Env": "test"}}, nil)

	lister := Route53RecoveryControlConfigControlPanelLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	defaultPanel := resources[0].(*Route53RecoveryControlConfigControlPanel)
	a.NotNil(defaultPanel.Filter())
	custom := resources[1].(*Route53RecoveryControlConfigControlPanel)
	a.Nil(custom.Filter())
	a.Equal("test", custom.Tags["Env"])
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigControlPanel_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("DeleteControlPanel", mock.Anything, &route53recoverycontrolconfig.DeleteControlPanelInput{
		ControlPanelArn: ptr.String("arn:panel/custom"),
	}).Return(&route53recoverycontrolconfig.DeleteControlPanelOutput{}, nil)

	r := Route53RecoveryControlConfigControlPanel{svc: mockSvc, ARN: ptr.String("arn:panel/custom"),
		Name: ptr.String("custom")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigControlPanel_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryControlConfigControlPanel{
		ARN:                 ptr.String("arn:panel/custom"),
		Name:                ptr.String("custom"),
		ClusterARN:          ptr.String("arn:cluster/one"),
		Status:              "DEPLOYED",
		DefaultControlPanel: ptr.Bool(false),
		RoutingControlCount: ptr.Int32(2),
		Owner:               ptr.String("012345678901"),
		Tags:                map[string]string{"Env": "test"},
	}

	props := r.Properties()
	a.Equal("arn:panel/custom", props.Get("ARN"))
	a.Equal("custom", props.Get("Name"))
	a.Equal("arn:cluster/one", props.Get("ClusterARN"))
	a.Equal("DEPLOYED", props.Get("Status"))
	a.Equal("false", props.Get("DefaultControlPanel"))
	a.Equal("2", props.Get("RoutingControlCount"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("custom", r.String())
}

func Test_Mock_Route53RecoveryControlConfigControlPanel_Filter(t *testing.T) {
	a := assert.New(t)
	account := ptr.String("012345678901")

	a.Nil((&Route53RecoveryControlConfigControlPanel{accountID: account, Owner: account,
		DefaultControlPanel: ptr.Bool(false), Status: "DEPLOYED"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigControlPanel{accountID: account, Owner: account,
		DefaultControlPanel: ptr.Bool(true), Status: "DEPLOYED"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigControlPanel{accountID: account, Owner: account,
		Status: "PENDING_DELETION"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigControlPanel{accountID: account, Owner: ptr.String("999999999999"),
		Status: "DEPLOYED"}).Filter())
}
