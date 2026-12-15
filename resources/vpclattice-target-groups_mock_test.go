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

func Test_Mock_VPCLatticeTargetGroup_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("ListTargetGroups", mock.Anything, mock.MatchedBy(func(in *vpclattice.ListTargetGroupsInput) bool {
		return in.NextToken == nil
	})).Return(&vpclattice.ListTargetGroupsOutput{
		Items: []vpclatticetypes.TargetGroupSummary{{
			Id:   ptr.String("tg-1"),
			Name: ptr.String("targets-1"),
			Type: vpclatticetypes.TargetGroupTypeInstance,
			Port: ptr.Int32(80),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListTargetGroups", mock.Anything, mock.MatchedBy(func(in *vpclattice.ListTargetGroupsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&vpclattice.ListTargetGroupsOutput{
		Items: []vpclatticetypes.TargetGroupSummary{{
			Id:   ptr.String("tg-2"),
			Name: ptr.String("targets-2"),
			Type: vpclatticetypes.TargetGroupTypeLambda,
		}},
	}, nil).Once()

	lister := VPCLatticeTargetGroupLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("INSTANCE", resources[0].(*VPCLatticeTargetGroup).Type)
	a.Equal("LAMBDA", resources[1].(*VPCLatticeTargetGroup).Type)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeTargetGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteTargetGroup", mock.Anything, &vpclattice.DeleteTargetGroupInput{
		TargetGroupIdentifier: ptr.String("tg-1"),
	}).Return(&vpclattice.DeleteTargetGroupOutput{}, nil).Once()

	r := VPCLatticeTargetGroup{svc: mockSvc, ID: ptr.String("tg-1"), Name: ptr.String("targets-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeTargetGroup_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeTargetGroup{
		ID:       ptr.String("tg-1"),
		Name:     ptr.String("targets-1"),
		Type:     "IP",
		Status:   "ACTIVE",
		Protocol: "HTTP",
		Port:     ptr.Int32(8080),
		VpcID:    ptr.String("vpc-123"),
	}

	props := r.Properties()
	a.Equal("tg-1", props.Get("ID"))
	a.Equal("IP", props.Get("Type"))
	a.Equal("HTTP", props.Get("Protocol"))
	a.Equal("8080", props.Get("Port"))
	a.Equal("vpc-123", props.Get("VpcID"))
	a.Equal("targets-1", r.String())
	a.Nil(r.Filter())

	r.Status = string(vpclatticetypes.TargetGroupStatusDeleteInProgress)
	a.NotNil(r.Filter())
}
