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

func Test_Mock_VPCLatticeResourceConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("ListResourceConfigurations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListResourceConfigurationsInput) bool {
			return in.NextToken == nil
		})).Return(&vpclattice.ListResourceConfigurationsOutput{
		Items: []vpclatticetypes.ResourceConfigurationSummary{{
			Id:   ptr.String("rcfg-1"),
			Name: ptr.String("database"),
			Arn:  ptr.String("arn:aws:vpc-lattice:us-east-2:012345678901:resourceconfiguration/rcfg-1"),
			Type: vpclatticetypes.ResourceConfigurationTypeSingle,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListResourceConfigurations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListResourceConfigurationsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&vpclattice.ListResourceConfigurationsOutput{
		Items: []vpclatticetypes.ResourceConfigurationSummary{{
			Id:            ptr.String("rcfg-2"),
			Name:          ptr.String("managed"),
			Arn:           ptr.String("arn:aws:vpc-lattice:us-east-2:012345678901:resourceconfiguration/rcfg-2"),
			AmazonManaged: ptr.Bool(true),
		}},
	}, nil).Once()

	lister := VPCLatticeResourceConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*VPCLatticeResourceConfiguration).Filter())
	a.NotNil(resources[1].(*VPCLatticeResourceConfiguration).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeResourceConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteResourceConfiguration", mock.Anything, &vpclattice.DeleteResourceConfigurationInput{
		ResourceConfigurationIdentifier: ptr.String("rcfg-1"),
	}).Return(&vpclattice.DeleteResourceConfigurationOutput{}, nil).Once()

	r := VPCLatticeResourceConfiguration{svc: mockSvc, ID: ptr.String("rcfg-1"), Name: ptr.String("database")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeResourceConfiguration_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeResourceConfiguration{
		ID:                ptr.String("rcfg-1"),
		Name:              ptr.String("database"),
		Type:              "SINGLE",
		Status:            "ACTIVE",
		ResourceGatewayID: ptr.String("rgw-1"),
		OwnerAccountID:    "999999999999",
		accountID:         "012345678901",
	}

	props := r.Properties()
	a.Equal("rcfg-1", props.Get("ID"))
	a.Equal("SINGLE", props.Get("Type"))
	a.Equal("rgw-1", props.Get("ResourceGatewayID"))
	a.Equal("database", r.String())
	a.NotNil(r.Filter())

	r.OwnerAccountID = "012345678901"
	a.Nil(r.Filter())
}
