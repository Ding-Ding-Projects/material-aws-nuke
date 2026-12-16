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

func Test_Mock_VPCLatticeService_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("ListServices", mock.Anything, mock.MatchedBy(func(in *vpclattice.ListServicesInput) bool {
		return in.NextToken == nil
	})).Return(&vpclattice.ListServicesOutput{
		Items: []vpclatticetypes.ServiceSummary{{
			Id:     ptr.String("svc-1"),
			Name:   ptr.String("service-1"),
			Arn:    ptr.String("arn:aws:vpc-lattice:us-east-2:012345678901:service/svc-1"),
			Status: vpclatticetypes.ServiceStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListServices", mock.Anything, mock.MatchedBy(func(in *vpclattice.ListServicesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&vpclattice.ListServicesOutput{
		Items: []vpclatticetypes.ServiceSummary{{
			Id:     ptr.String("svc-2"),
			Name:   ptr.String("service-2"),
			Arn:    ptr.String("arn:aws:vpc-lattice:us-east-2:999999999999:service/svc-2"),
			Status: vpclatticetypes.ServiceStatusActive,
		}},
	}, nil).Once()

	lister := VPCLatticeServiceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*VPCLatticeService).Filter())
	a.NotNil(resources[1].(*VPCLatticeService).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeService_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteService", mock.Anything, &vpclattice.DeleteServiceInput{
		ServiceIdentifier: ptr.String("svc-1"),
	}).Return(&vpclattice.DeleteServiceOutput{}, nil).Once()

	r := VPCLatticeService{svc: mockSvc, ID: ptr.String("svc-1"), Name: ptr.String("service-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeService_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeService{
		ID:               ptr.String("svc-1"),
		Name:             ptr.String("service-1"),
		Status:           string(vpclatticetypes.ServiceStatusDeleteInProgress),
		CustomDomainName: ptr.String("api.example.com"),
		OwnerAccountID:   "012345678901",
		accountID:        "012345678901",
	}

	props := r.Properties()
	a.Equal("svc-1", props.Get("ID"))
	a.Equal("service-1", props.Get("Name"))
	a.Equal("DELETE_IN_PROGRESS", props.Get("Status"))
	a.Equal("api.example.com", props.Get("CustomDomainName"))
	a.Equal("service-1", r.String())
	a.NotNil(r.Filter())

	r.Status = string(vpclatticetypes.ServiceStatusActive)
	a.Nil(r.Filter())
}
