package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/paymentcryptography"
	paymentcryptographytypes "github.com/aws/aws-sdk-go-v2/service/paymentcryptography/types"
)

type mockPaymentCryptographyAliasClient struct {
	mock.Mock
}

func (m *mockPaymentCryptographyAliasClient) ListAliases(ctx context.Context,
	params *paymentcryptography.ListAliasesInput, _ ...func(*paymentcryptography.Options),
) (*paymentcryptography.ListAliasesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*paymentcryptography.ListAliasesOutput), args.Error(1)
}

func (m *mockPaymentCryptographyAliasClient) DeleteAlias(ctx context.Context,
	params *paymentcryptography.DeleteAliasInput, _ ...func(*paymentcryptography.Options),
) (*paymentcryptography.DeleteAliasOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*paymentcryptography.DeleteAliasOutput), args.Error(1)
}

func Test_Mock_PaymentCryptographyAlias_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPaymentCryptographyAliasClient)

	mockSvc.On("ListAliases", mock.Anything, mock.MatchedBy(func(in *paymentcryptography.ListAliasesInput) bool {
		return in.NextToken == nil
	})).Return(&paymentcryptography.ListAliasesOutput{
		Aliases: []paymentcryptographytypes.Alias{
			{
				AliasName: ptr.String("alias/name-1"),
				KeyArn:    ptr.String("keyarn-1"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAliases", mock.Anything, mock.MatchedBy(func(in *paymentcryptography.ListAliasesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&paymentcryptography.ListAliasesOutput{
		Aliases: []paymentcryptographytypes.Alias{
			{
				AliasName: ptr.String("alias/name-2"),
				KeyArn:    ptr.String("keyarn-2"),
			},
		},
	}, nil).Once()

	lister := PaymentCryptographyAliasLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PaymentCryptographyAlias)
	a.Equal("alias/name-1", ptr.ToString(first.Name))
	a.Equal("keyarn-1", ptr.ToString(first.KeyARN))

	second := resources[1].(*PaymentCryptographyAlias)
	a.Equal("alias/name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PaymentCryptographyAlias_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPaymentCryptographyAliasClient)

	resource := PaymentCryptographyAlias{
		svc:  mockSvc,
		Name: ptr.String("alias/name-1"),
	}

	mockSvc.On("DeleteAlias", mock.Anything, &paymentcryptography.DeleteAliasInput{
		AliasName: resource.Name,
	}).Return(&paymentcryptography.DeleteAliasOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PaymentCryptographyAlias_Properties(t *testing.T) {
	a := assert.New(t)

	resource := PaymentCryptographyAlias{
		Name:   ptr.String("alias/name-1"),
		KeyARN: ptr.String("keyarn-1"),
	}

	props := resource.Properties()
	a.Equal("alias/name-1", props.Get("Name"))
	a.Equal("keyarn-1", props.Get("KeyARN"))
}

func Test_PaymentCryptographyAlias_String(t *testing.T) {
	a := assert.New(t)

	resource := PaymentCryptographyAlias{
		Name: ptr.String("alias/name-1"),
	}

	a.Equal("alias/name-1", resource.String())
}
