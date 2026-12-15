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

type mockLicenseManagerLicenseAssetRulesetClient struct {
	mock.Mock
}

func (m *mockLicenseManagerLicenseAssetRulesetClient) ListLicenseAssetRulesets(
	ctx context.Context, params *licensemanager.ListLicenseAssetRulesetsInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListLicenseAssetRulesetsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListLicenseAssetRulesetsOutput), args.Error(1)
}

func (m *mockLicenseManagerLicenseAssetRulesetClient) DeleteLicenseAssetRuleset(
	ctx context.Context, params *licensemanager.DeleteLicenseAssetRulesetInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteLicenseAssetRulesetOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteLicenseAssetRulesetOutput), args.Error(1)
}

func Test_Mock_LicenseManagerLicenseAssetRuleset_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseAssetRulesetClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListLicenseAssetRulesetsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListLicenseAssetRulesetsInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerLicenseAssetRuleset-page-2"
	})

	page1 := &licensemanager.ListLicenseAssetRulesetsOutput{
		LicenseAssetRulesets: []licensemanagertypes.LicenseAssetRuleset{{
			LicenseAssetRulesetArn: ptr.String("test-arn"),
			Name:                   ptr.String("test-name"),
			Description:            ptr.String("test-description"),
		}},
		NextToken: ptr.String("LicenseManagerLicenseAssetRuleset-page-2"),
	}
	page2 := &licensemanager.ListLicenseAssetRulesetsOutput{
		LicenseAssetRulesets: []licensemanagertypes.LicenseAssetRuleset{{
			LicenseAssetRulesetArn: ptr.String("test-arn-2"),
		}},
	}

	mockSvc.On("ListLicenseAssetRulesets", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListLicenseAssetRulesets", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerLicenseAssetRulesetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerLicenseAssetRuleset)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-name", *first.Name)
	a.Equal("test-description", *first.Description)

	second := resources[1].(*LicenseManagerLicenseAssetRuleset)
	a.Equal("test-arn-2", *second.ARN)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerLicenseAssetRuleset_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerLicenseAssetRulesetClient)
	resource := LicenseManagerLicenseAssetRuleset{
		svc:         mockSvc,
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
	}

	mockSvc.On("DeleteLicenseAssetRuleset", mock.Anything, &licensemanager.DeleteLicenseAssetRulesetInput{
		LicenseAssetRulesetArn: resource.ARN,
	}).Return(&licensemanager.DeleteLicenseAssetRulesetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerLicenseAssetRuleset_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerLicenseAssetRuleset{
		ARN:         ptr.String("test-arn"),
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
	}

	props := resource.Properties()
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-description", props.Get("Description"))

	a.Equal("test-name", resource.String())
}
