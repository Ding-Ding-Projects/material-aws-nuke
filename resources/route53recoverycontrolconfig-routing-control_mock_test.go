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

func Test_Mock_Route53RecoveryControlConfigRoutingControl_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("ListControlPanels", mock.Anything, mock.Anything).
		Return(&route53recoverycontrolconfig.ListControlPanelsOutput{
			ControlPanels: []arcconfigtypes.ControlPanel{
				{ControlPanelArn: ptr.String("arn:panel/default"), DefaultControlPanel: ptr.Bool(true)},
			},
		}, nil).Once()
	mockSvc.On("ListRoutingControls", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListRoutingControlsInput) bool {
			return *in.ControlPanelArn == "arn:panel/default" && in.NextToken == nil
		})).
		Return(&route53recoverycontrolconfig.ListRoutingControlsOutput{
			RoutingControls: []arcconfigtypes.RoutingControl{
				{RoutingControlArn: ptr.String("arn:rc/one"), Name: ptr.String("one"),
					ControlPanelArn: ptr.String("arn:panel/default"), Status: arcconfigtypes.StatusDeployed},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListRoutingControls", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListRoutingControlsInput) bool {
			return *in.ControlPanelArn == "arn:panel/default" && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoverycontrolconfig.ListRoutingControlsOutput{
			RoutingControls: []arcconfigtypes.RoutingControl{
				{RoutingControlArn: ptr.String("arn:rc/two"), Name: ptr.String("two"),
					ControlPanelArn: ptr.String("arn:panel/default"), Status: arcconfigtypes.StatusPendingDeletion},
			},
		}, nil).Once()

	lister := Route53RecoveryControlConfigRoutingControlLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*Route53RecoveryControlConfigRoutingControl).String())
	a.Nil(resources[0].(*Route53RecoveryControlConfigRoutingControl).Filter())
	a.NotNil(resources[1].(*Route53RecoveryControlConfigRoutingControl).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigRoutingControl_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("DeleteRoutingControl", mock.Anything, &route53recoverycontrolconfig.DeleteRoutingControlInput{
		RoutingControlArn: ptr.String("arn:rc/one"),
	}).Return(&route53recoverycontrolconfig.DeleteRoutingControlOutput{}, nil)

	r := Route53RecoveryControlConfigRoutingControl{svc: mockSvc, ARN: ptr.String("arn:rc/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigRoutingControl_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryControlConfigRoutingControl{
		ARN:             ptr.String("arn:rc/one"),
		Name:            ptr.String("one"),
		ControlPanelARN: ptr.String("arn:panel/default"),
		Status:          "DEPLOYED",
		Owner:           ptr.String("012345678901"),
	}

	props := r.Properties()
	a.Equal("arn:rc/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("arn:panel/default", props.Get("ControlPanelARN"))
	a.Equal("DEPLOYED", props.Get("Status"))
	a.Equal("012345678901", props.Get("Owner"))
	a.Equal("one", r.String())
}

func Test_Mock_Route53RecoveryControlConfigRoutingControl_Filter(t *testing.T) {
	a := assert.New(t)
	account := ptr.String("012345678901")

	a.Nil((&Route53RecoveryControlConfigRoutingControl{accountID: account, Owner: account, Status: "DEPLOYED"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigRoutingControl{accountID: account, Owner: ptr.String("999999999999"),
		Status: "DEPLOYED"}).Filter())
}
