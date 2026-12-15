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

type mockLicenseManagerLicenseClient struct {
	mock.Mock
}

func (m *mockLicenseManagerLicenseClient) ListLicenses(
	ctx context.Context, params *licensemanager.ListLicensesInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListLicensesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListLicensesOutput), args.Error(1)
}

func (m *mockLicenseManagerLicenseClient) DeleteLicense(
	ctx context.Context, params *licensemanager.DeleteLicenseInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteLicenseOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteLicenseOutput), args.Error(1)
}

func Test_Mock_LicenseManagerLicense_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListLicensesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListLicensesInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerLicense-page-2"
	})

	page1 := &licensemanager.ListLicensesOutput{
		Licenses: []licensemanagertypes.License{{
			LicenseArn:  ptr.String("test-arn"),
			LicenseName: ptr.String("test-name"),
			ProductName: ptr.String("test-product-name"),
			ProductSKU:  ptr.String("test-product-sku"),
			Status:      licensemanagertypes.LicenseStatusAvailable,
			Version:     ptr.String("1"),
			HomeRegion:  ptr.String("us-east-2"),
			Beneficiary: ptr.String("test-beneficiary"),
		}},
		NextToken: ptr.String("LicenseManagerLicense-page-2"),
	}
	page2 := &licensemanager.ListLicensesOutput{
		Licenses: []licensemanagertypes.License{{
			LicenseArn: ptr.String("test-arn-2"),
		}},
	}

	mockSvc.On("ListLicenses", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListLicenses", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerLicenseLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerLicense)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-name", *first.Name)
	a.Equal("test-product-name", *first.ProductName)
	a.Equal("test-product-sku", *first.ProductSKU)
	a.Equal(string(licensemanagertypes.LicenseStatusAvailable), first.Status)
	a.Equal("1", *first.Version)
	a.Equal("us-east-2", *first.HomeRegion)
	a.Equal("test-beneficiary", *first.Beneficiary)

	second := resources[1].(*LicenseManagerLicense)
	a.Equal("test-arn-2", *second.ARN)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerLicense_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseClient)
	resource := LicenseManagerLicense{
		svc:         mockSvc,
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		ProductName: ptr.String("test-product-name"),
		ProductSKU:  ptr.String("test-product-sku"),
		Status:      string(licensemanagertypes.LicenseStatusAvailable),
		Version:     ptr.String("1"),
		HomeRegion:  ptr.String("us-east-2"),
		Beneficiary: ptr.String("test-beneficiary"),
	}

	mockSvc.On("DeleteLicense", mock.Anything, &licensemanager.DeleteLicenseInput{
		LicenseArn:    resource.ARN,
		SourceVersion: resource.Version,
	}).Return(&licensemanager.DeleteLicenseOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerLicense_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerLicense{
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		ProductName: ptr.String("test-product-name"),
		ProductSKU:  ptr.String("test-product-sku"),
		Status:      string(licensemanagertypes.LicenseStatusAvailable),
		Version:     ptr.String("1"),
		HomeRegion:  ptr.String("us-east-2"),
		Beneficiary: ptr.String("test-beneficiary"),
	}

	props := resource.Properties()
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-product-name", props.Get("ProductName"))
	a.Equal("test-product-sku", props.Get("ProductSKU"))
	a.Equal(string(licensemanagertypes.LicenseStatusAvailable), props.Get("Status"))
	a.Equal("1", props.Get("Version"))
	a.Equal("us-east-2", props.Get("HomeRegion"))
	a.Equal("test-beneficiary", props.Get("Beneficiary"))

	a.Equal("test-name", resource.String())
}

func Test_LicenseManagerLicense_Filter(t *testing.T) {
	a := assert.New(t)

	region := testListerOpts.Region.Name
	otherRegion := "ap-southeast-2"

	deleted := LicenseManagerLicense{
		Status:     string(licensemanagertypes.LicenseStatusDeleted),
		region:     region,
		HomeRegion: ptr.String(region),
	}
	a.NotNil(deleted.Filter())

	pending := LicenseManagerLicense{
		Status:     string(licensemanagertypes.LicenseStatusPendingDelete),
		region:     region,
		HomeRegion: ptr.String(region),
	}
	a.NotNil(pending.Filter())

	elsewhere := LicenseManagerLicense{
		Status:     string(licensemanagertypes.LicenseStatusAvailable),
		region:     region,
		HomeRegion: ptr.String(otherRegion),
	}
	err := elsewhere.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "home region "+otherRegion)

	kept := LicenseManagerLicense{
		Status:     string(licensemanagertypes.LicenseStatusAvailable),
		region:     region,
		HomeRegion: ptr.String(region),
	}
	a.Nil(kept.Filter())
}

func Test_Mock_LicenseManagerLicense_List_Region(t *testing.T) {
	a := assert.New(t)

	region := testListerOpts.Region.Name

	mockSvc := new(mockLicenseManagerLicenseClient)
	mockSvc.On("ListLicenses", mock.Anything, mock.Anything).Return(&licensemanager.ListLicensesOutput{
		Licenses: []licensemanagertypes.License{{LicenseArn: ptr.String("arn"), HomeRegion: ptr.String(region)}},
	}, nil)

	lister := LicenseManagerLicenseLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 1)

	// The lister records the Region it ran in so Filter can compare it with the home Region.
	a.Equal(region, resources[0].(*LicenseManagerLicense).region)
	a.Nil(resources[0].(*LicenseManagerLicense).Filter())
}
