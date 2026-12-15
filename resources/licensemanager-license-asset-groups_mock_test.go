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

type mockLicenseManagerLicenseAssetGroupClient struct {
	mock.Mock
}

func (m *mockLicenseManagerLicenseAssetGroupClient) ListLicenseAssetGroups(
	ctx context.Context, params *licensemanager.ListLicenseAssetGroupsInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListLicenseAssetGroupsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListLicenseAssetGroupsOutput), args.Error(1)
}

func (m *mockLicenseManagerLicenseAssetGroupClient) DeleteLicenseAssetGroup(
	ctx context.Context, params *licensemanager.DeleteLicenseAssetGroupInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteLicenseAssetGroupOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteLicenseAssetGroupOutput), args.Error(1)
}

func Test_Mock_LicenseManagerLicenseAssetGroup_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseAssetGroupClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListLicenseAssetGroupsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListLicenseAssetGroupsInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerLicenseAssetGroup-page-2"
	})

	page1 := &licensemanager.ListLicenseAssetGroupsOutput{
		LicenseAssetGroups: []licensemanagertypes.LicenseAssetGroup{{
			LicenseAssetGroupArn: ptr.String("test-arn"),
			Name:                 ptr.String("test-name"),
			Status:               licensemanagertypes.LicenseAssetGroupStatusActive,
			Description:          ptr.String("test-description"),
		}},
		NextToken: ptr.String("LicenseManagerLicenseAssetGroup-page-2"),
	}
	page2 := &licensemanager.ListLicenseAssetGroupsOutput{
		LicenseAssetGroups: []licensemanagertypes.LicenseAssetGroup{{
			LicenseAssetGroupArn: ptr.String("test-arn-2"),
		}},
	}

	mockSvc.On("ListLicenseAssetGroups", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListLicenseAssetGroups", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerLicenseAssetGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerLicenseAssetGroup)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-name", *first.Name)
	a.Equal(string(licensemanagertypes.LicenseAssetGroupStatusActive), first.Status)
	a.Equal("test-description", *first.Description)

	second := resources[1].(*LicenseManagerLicenseAssetGroup)
	a.Equal("test-arn-2", *second.ARN)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerLicenseAssetGroup_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseAssetGroupClient)
	resource := LicenseManagerLicenseAssetGroup{
		svc:         mockSvc,
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		Status:      string(licensemanagertypes.LicenseAssetGroupStatusActive),
		Description: ptr.String("test-description"),
	}

	mockSvc.On("DeleteLicenseAssetGroup", mock.Anything, &licensemanager.DeleteLicenseAssetGroupInput{
		LicenseAssetGroupArn: resource.ARN,
	}).Return(&licensemanager.DeleteLicenseAssetGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerLicenseAssetGroup_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerLicenseAssetGroup{
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		Status:      string(licensemanagertypes.LicenseAssetGroupStatusActive),
		Description: ptr.String("test-description"),
	}

	props := resource.Properties()
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal(string(licensemanagertypes.LicenseAssetGroupStatusActive), props.Get("Status"))
	a.Equal("test-description", props.Get("Description"))

	a.Equal("test-name", resource.String())
}

func Test_LicenseManagerLicenseAssetGroup_Filter(t *testing.T) {
	a := assert.New(t)

	filtered := LicenseManagerLicenseAssetGroup{Status: string(licensemanagertypes.LicenseAssetGroupStatusDeleted)}
	err := filtered.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "already deleted")

	kept := LicenseManagerLicenseAssetGroup{Status: string(licensemanagertypes.LicenseAssetGroupStatusActive)}
	a.Nil(kept.Filter())
}
