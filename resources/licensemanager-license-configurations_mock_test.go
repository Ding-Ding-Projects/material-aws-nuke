package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/licensemanager"
	licensemanagertypes "github.com/aws/aws-sdk-go-v2/service/licensemanager/types"
)

type mockLicenseManagerLicenseConfigurationClient struct {
	mock.Mock
}

func (m *mockLicenseManagerLicenseConfigurationClient) ListLicenseConfigurations(
	ctx context.Context, params *licensemanager.ListLicenseConfigurationsInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListLicenseConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListLicenseConfigurationsOutput), args.Error(1)
}

func (m *mockLicenseManagerLicenseConfigurationClient) DeleteLicenseConfiguration(
	ctx context.Context, params *licensemanager.DeleteLicenseConfigurationInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteLicenseConfigurationOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteLicenseConfigurationOutput), args.Error(1)
}

func Test_Mock_LicenseManagerLicenseConfiguration_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseConfigurationClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListLicenseConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListLicenseConfigurationsInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerLicenseConfiguration-page-2"
	})

	page1 := &licensemanager.ListLicenseConfigurationsOutput{
		LicenseConfigurations: []licensemanagertypes.LicenseConfiguration{{
			LicenseConfigurationId:  ptr.String("test-id"),
			Name:                    ptr.String("test-name"),
			LicenseConfigurationArn: ptr.String("test-arn"),
			Status:                  ptr.String("AVAILABLE"),
			LicenseCountingType:     licensemanagertypes.LicenseCountingTypeVcpu,
			Description:             ptr.String("test-description"),
			OwnerAccountId:          ptr.String("012345678901"),
		}},
		NextToken: ptr.String("LicenseManagerLicenseConfiguration-page-2"),
	}
	page2 := &licensemanager.ListLicenseConfigurationsOutput{
		LicenseConfigurations: []licensemanagertypes.LicenseConfiguration{{
			LicenseConfigurationId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListLicenseConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListLicenseConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerLicenseConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerLicenseConfiguration)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("AVAILABLE", *first.Status)
	a.Equal(string(licensemanagertypes.LicenseCountingTypeVcpu), first.CountingType)
	a.Equal("test-description", *first.Description)
	a.Equal("012345678901", *first.OwnerAccountID)

	second := resources[1].(*LicenseManagerLicenseConfiguration)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerLicenseConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseConfigurationClient)
	resource := LicenseManagerLicenseConfiguration{
		svc:            mockSvc,
		ID:             ptr.String("test-id"),
		Name:           ptr.String("test-name"),
		ARN:            ptr.String("test-arn"),
		Status:         ptr.String("AVAILABLE"),
		CountingType:   string(licensemanagertypes.LicenseCountingTypeVcpu),
		Description:    ptr.String("test-description"),
		OwnerAccountID: ptr.String("012345678901"),
	}

	mockSvc.On("DeleteLicenseConfiguration", mock.Anything, &licensemanager.DeleteLicenseConfigurationInput{
		LicenseConfigurationArn: resource.ARN,
	}).Return(&licensemanager.DeleteLicenseConfigurationOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerLicenseConfiguration_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerLicenseConfiguration{
		ID:             ptr.String("test-id"),
		Name:           ptr.String("test-name"),
		ARN:            ptr.String("test-arn"),
		Status:         ptr.String("AVAILABLE"),
		CountingType:   string(licensemanagertypes.LicenseCountingTypeVcpu),
		Description:    ptr.String("test-description"),
		OwnerAccountID: ptr.String("012345678901"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("AVAILABLE", props.Get("Status"))
	a.Equal(string(licensemanagertypes.LicenseCountingTypeVcpu), props.Get("CountingType"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal("012345678901", props.Get("OwnerAccountID"))

	a.Equal("test-name", resource.String())
}
