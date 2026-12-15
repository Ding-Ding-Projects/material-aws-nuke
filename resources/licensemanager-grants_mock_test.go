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

type mockLicenseManagerGrantClient struct {
	mock.Mock
}

func (m *mockLicenseManagerGrantClient) ListDistributedGrants(
	ctx context.Context, params *licensemanager.ListDistributedGrantsInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListDistributedGrantsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListDistributedGrantsOutput), args.Error(1)
}

func (m *mockLicenseManagerGrantClient) DeleteGrant(
	ctx context.Context, params *licensemanager.DeleteGrantInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteGrantOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteGrantOutput), args.Error(1)
}

func Test_Mock_LicenseManagerGrant_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerGrantClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListDistributedGrantsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListDistributedGrantsInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerGrant-page-2"
	})

	page1 := &licensemanager.ListDistributedGrantsOutput{
		Grants: []licensemanagertypes.Grant{{
			GrantArn:            ptr.String("test-arn"),
			GrantName:           ptr.String("test-name"),
			GrantStatus:         licensemanagertypes.GrantStatusActive,
			Version:             ptr.String("1"),
			LicenseArn:          ptr.String("test-license-arn"),
			GranteePrincipalArn: ptr.String("test-grantee-principal-arn"),
			HomeRegion:          ptr.String("us-east-2"),
		}},
		NextToken: ptr.String("LicenseManagerGrant-page-2"),
	}
	page2 := &licensemanager.ListDistributedGrantsOutput{
		Grants: []licensemanagertypes.Grant{{
			GrantArn: ptr.String("test-arn-2"),
		}},
	}

	mockSvc.On("ListDistributedGrants", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDistributedGrants", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerGrantLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerGrant)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-name", *first.Name)
	a.Equal(string(licensemanagertypes.GrantStatusActive), first.Status)
	a.Equal("1", *first.Version)
	a.Equal("test-license-arn", *first.LicenseARN)
	a.Equal("test-grantee-principal-arn", *first.GranteePrincipalARN)
	a.Equal("us-east-2", *first.HomeRegion)

	second := resources[1].(*LicenseManagerGrant)
	a.Equal("test-arn-2", *second.ARN)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerGrant_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerGrantClient)
	resource := LicenseManagerGrant{
		svc:                 mockSvc,
		ARN:                 ptr.String("test-arn"),
		Name:                ptr.String("test-name"),
		Status:              string(licensemanagertypes.GrantStatusActive),
		Version:             ptr.String("1"),
		LicenseARN:          ptr.String("test-license-arn"),
		GranteePrincipalARN: ptr.String("test-grantee-principal-arn"),
		HomeRegion:          ptr.String("us-east-2"),
	}

	mockSvc.On("DeleteGrant", mock.Anything, &licensemanager.DeleteGrantInput{
		GrantArn: resource.ARN,
		Version:  resource.Version,
	}).Return(&licensemanager.DeleteGrantOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerGrant_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerGrant{
		ARN:                 ptr.String("test-arn"),
		Name:                ptr.String("test-name"),
		Status:              string(licensemanagertypes.GrantStatusActive),
		Version:             ptr.String("1"),
		LicenseARN:          ptr.String("test-license-arn"),
		GranteePrincipalARN: ptr.String("test-grantee-principal-arn"),
		HomeRegion:          ptr.String("us-east-2"),
	}

	props := resource.Properties()
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal(string(licensemanagertypes.GrantStatusActive), props.Get("Status"))
	a.Equal("1", props.Get("Version"))
	a.Equal("test-license-arn", props.Get("LicenseARN"))
	a.Equal("test-grantee-principal-arn", props.Get("GranteePrincipalARN"))
	a.Equal("us-east-2", props.Get("HomeRegion"))

	a.Equal("test-name", resource.String())
}

func Test_LicenseManagerGrant_Filter(t *testing.T) {
	a := assert.New(t)

	region := testListerOpts.Region.Name
	otherRegion := "ap-southeast-2"

	deleted := LicenseManagerGrant{
		Status:     string(licensemanagertypes.GrantStatusDeleted),
		region:     region,
		HomeRegion: ptr.String(region),
	}
	a.NotNil(deleted.Filter())

	pending := LicenseManagerGrant{
		Status:     string(licensemanagertypes.GrantStatusPendingDelete),
		region:     region,
		HomeRegion: ptr.String(region),
	}
	a.NotNil(pending.Filter())

	elsewhere := LicenseManagerGrant{
		Status:     string(licensemanagertypes.GrantStatusActive),
		region:     region,
		HomeRegion: ptr.String(otherRegion),
	}
	err := elsewhere.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "home region "+otherRegion)

	kept := LicenseManagerGrant{
		Status:     string(licensemanagertypes.GrantStatusActive),
		region:     region,
		HomeRegion: ptr.String(region),
	}
	a.Nil(kept.Filter())
}

func Test_Mock_LicenseManagerGrant_List_Region(t *testing.T) {
	a := assert.New(t)

	region := testListerOpts.Region.Name

	mockSvc := new(mockLicenseManagerGrantClient)
	mockSvc.On("ListDistributedGrants", mock.Anything, mock.Anything).Return(&licensemanager.ListDistributedGrantsOutput{
		Grants: []licensemanagertypes.Grant{{GrantArn: ptr.String("arn"), HomeRegion: ptr.String(region)}},
	}, nil)

	lister := LicenseManagerGrantLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 1)

	// The lister records the Region it ran in so Filter can compare it with the home Region.
	a.Equal(region, resources[0].(*LicenseManagerGrant).region)
	a.Nil(resources[0].(*LicenseManagerGrant).Filter())
}
