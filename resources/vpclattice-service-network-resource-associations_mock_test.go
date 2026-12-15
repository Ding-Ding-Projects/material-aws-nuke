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

const (
	testServiceNetwork1 = "sn-1"
	testServiceNetwork2 = "sn-2"
)

func Test_Mock_VPCLatticeServiceNetworkResourceAssociation_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)
	expectVPCLatticeServiceNetworks(mockSvc)

	mockSvc.On("ListServiceNetworkResourceAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkResourceAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == testServiceNetwork1 && in.NextToken == nil
		})).Return(&vpclattice.ListServiceNetworkResourceAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkResourceAssociationSummary{{
			Id:                      ptr.String("snra-1"),
			ResourceConfigurationId: ptr.String("rcfg-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListServiceNetworkResourceAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkResourceAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == testServiceNetwork1 && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&vpclattice.ListServiceNetworkResourceAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkResourceAssociationSummary{{
			Id:                   ptr.String("snra-2"),
			IsManagedAssociation: ptr.Bool(true),
		}},
	}, nil).Once()
	mockSvc.On("ListServiceNetworkResourceAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkResourceAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == testServiceNetwork2
		})).Return(&vpclattice.ListServiceNetworkResourceAssociationsOutput{}, nil).Once()

	lister := VPCLatticeServiceNetworkResourceAssociationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*VPCLatticeServiceNetworkResourceAssociation).Filter())
	a.NotNil(resources[1].(*VPCLatticeServiceNetworkResourceAssociation).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeServiceNetworkResourceAssociation_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteServiceNetworkResourceAssociation", mock.Anything,
		&vpclattice.DeleteServiceNetworkResourceAssociationInput{
			ServiceNetworkResourceAssociationIdentifier: ptr.String("snra-1"),
		}).Return(&vpclattice.DeleteServiceNetworkResourceAssociationOutput{}, nil).Once()

	r := VPCLatticeServiceNetworkResourceAssociation{svc: mockSvc, ID: ptr.String("snra-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeServiceNetworkResourceAssociation_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeServiceNetworkResourceAssociation{
		ID:                        ptr.String("snra-1"),
		Status:                    string(vpclatticetypes.ServiceNetworkResourceAssociationStatusDeleteInProgress),
		ResourceConfigurationID:   ptr.String("rcfg-1"),
		ResourceConfigurationName: ptr.String("database"),
		ServiceNetworkID:          ptr.String(testServiceNetwork1),
		IsManagedAssociation:      ptr.Bool(false),
	}

	props := r.Properties()
	a.Equal("snra-1", props.Get("ID"))
	a.Equal("database", props.Get("ResourceConfigurationName"))
	a.Equal("false", props.Get("IsManagedAssociation"))
	a.Equal("snra-1", r.String())
	a.NotNil(r.Filter())

	r.Status = "ACTIVE"
	a.Nil(r.Filter())
}
