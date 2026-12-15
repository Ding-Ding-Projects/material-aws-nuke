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

type mockLicenseManagerTokenClient struct {
	mock.Mock
}

func (m *mockLicenseManagerTokenClient) ListTokens(
	ctx context.Context, params *licensemanager.ListTokensInput, _ ...func(*licensemanager.Options),
) (*licensemanager.ListTokensOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.ListTokensOutput), args.Error(1)
}

func (m *mockLicenseManagerTokenClient) DeleteToken(
	ctx context.Context, params *licensemanager.DeleteTokenInput, _ ...func(*licensemanager.Options),
) (*licensemanager.DeleteTokenOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*licensemanager.DeleteTokenOutput), args.Error(1)
}

func Test_Mock_LicenseManagerToken_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerTokenClient)
	firstPage := mock.MatchedBy(func(in *licensemanager.ListTokensInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *licensemanager.ListTokensInput) bool {
		return ptr.ToString(in.NextToken) == "LicenseManagerToken-page-2"
	})

	page1 := &licensemanager.ListTokensOutput{
		Tokens: []licensemanagertypes.TokenData{{
			TokenId:        ptr.String("test-id"),
			LicenseArn:     ptr.String("test-license-arn"),
			Status:         ptr.String("AVAILABLE"),
			TokenType:      ptr.String("REFRESH_TOKEN"),
			ExpirationTime: ptr.String("2030-01-01T00:00:00Z"),
		}},
		NextToken: ptr.String("LicenseManagerToken-page-2"),
	}
	page2 := &licensemanager.ListTokensOutput{
		Tokens: []licensemanagertypes.TokenData{{
			TokenId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListTokens", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListTokens", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LicenseManagerTokenLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LicenseManagerToken)
	a.Equal("test-id", *first.ID)
	a.Equal("test-license-arn", *first.LicenseARN)
	a.Equal("AVAILABLE", *first.Status)
	a.Equal("REFRESH_TOKEN", *first.TokenType)
	a.Equal("2030-01-01T00:00:00Z", *first.ExpirationTime)

	second := resources[1].(*LicenseManagerToken)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LicenseManagerToken_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLicenseManagerTokenClient)
	resource := LicenseManagerToken{
		svc:            mockSvc,
		ID:             ptr.String("test-id"),
		LicenseARN:     ptr.String("test-license-arn"),
		Status:         ptr.String("AVAILABLE"),
		TokenType:      ptr.String("REFRESH_TOKEN"),
		ExpirationTime: ptr.String("2030-01-01T00:00:00Z"),
	}

	mockSvc.On("DeleteToken", mock.Anything, &licensemanager.DeleteTokenInput{
		TokenId: resource.ID,
	}).Return(&licensemanager.DeleteTokenOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LicenseManagerToken_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LicenseManagerToken{
		ID:             ptr.String("test-id"),
		LicenseARN:     ptr.String("test-license-arn"),
		Status:         ptr.String("AVAILABLE"),
		TokenType:      ptr.String("REFRESH_TOKEN"),
		ExpirationTime: ptr.String("2030-01-01T00:00:00Z"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-license-arn", props.Get("LicenseARN"))
	a.Equal("AVAILABLE", props.Get("Status"))
	a.Equal("REFRESH_TOKEN", props.Get("TokenType"))
	a.Equal("2030-01-01T00:00:00Z", props.Get("ExpirationTime"))

	a.Equal("test-id", resource.String())
}
