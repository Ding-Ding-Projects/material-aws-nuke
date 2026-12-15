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

type mockLicenseManagerReportGeneratorClient struct {
	mock.Mock
}

func (m *mockLicenseManagerReportGeneratorClient) ListLicenseManagerReportGenerators(
	ctx context.Context, params *licensemanager.ListLicenseManagerReportGeneratorsInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListLicenseManagerReportGeneratorsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListLicenseManagerReportGeneratorsOutput), args.Error(1)
}

func (m *mockLicenseManagerReportGeneratorClient) DeleteLicenseManagerReportGenerator(
	ctx context.Context, params *licensemanager.DeleteLicenseManagerReportGeneratorInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteLicenseManagerReportGeneratorOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteLicenseManagerReportGeneratorOutput), args.Error(1)
}

func Test_Mock_LicenseManagerReportGenerator_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerReportGeneratorClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListLicenseManagerReportGeneratorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListLicenseManagerReportGeneratorsInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerReportGenerator-page-2"
	})

	page1 := &licensemanager.ListLicenseManagerReportGeneratorsOutput{
		ReportGenerators: []licensemanagertypes.ReportGenerator{{
			LicenseManagerReportGeneratorArn: ptr.String("test-arn"),
			ReportGeneratorName:              ptr.String("test-name"),
			Description:                      ptr.String("test-description"),
			CreateTime:                       ptr.String("2024-01-01T00:00:00Z"),
			Tags:                             []licensemanagertypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
		}},
		NextToken: ptr.String("LicenseManagerReportGenerator-page-2"),
	}
	page2 := &licensemanager.ListLicenseManagerReportGeneratorsOutput{
		ReportGenerators: []licensemanagertypes.ReportGenerator{{
			LicenseManagerReportGeneratorArn: ptr.String("test-arn-2"),
		}},
	}

	mockSvc.On("ListLicenseManagerReportGenerators", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListLicenseManagerReportGenerators", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerReportGeneratorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerReportGenerator)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-name", *first.Name)
	a.Equal("test-description", *first.Description)
	a.Equal("2024-01-01T00:00:00Z", *first.CreatedAt)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*LicenseManagerReportGenerator)
	a.Equal("test-arn-2", *second.ARN)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerReportGenerator_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerReportGeneratorClient)
	resource := LicenseManagerReportGenerator{
		svc:         mockSvc,
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.String("2024-01-01T00:00:00Z"),
		Tags:        map[string]string{"Environment": "test"},
	}

	mockSvc.On("DeleteLicenseManagerReportGenerator", mock.Anything, &licensemanager.DeleteLicenseManagerReportGeneratorInput{
		LicenseManagerReportGeneratorArn: resource.ARN,
	}).Return(&licensemanager.DeleteLicenseManagerReportGeneratorOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerReportGenerator_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerReportGenerator{
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.String("2024-01-01T00:00:00Z"),
		Tags:        map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal("2024-01-01T00:00:00Z", props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))

	a.Equal("test-name", resource.String())
}
