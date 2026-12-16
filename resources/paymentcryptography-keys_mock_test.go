package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/paymentcryptography"
	paymentcryptographytypes "github.com/aws/aws-sdk-go-v2/service/paymentcryptography/types"
)

type mockPaymentCryptographyKeyClient struct {
	mock.Mock
}

func (m *mockPaymentCryptographyKeyClient) ListKeys(ctx context.Context,
	params *paymentcryptography.ListKeysInput, _ ...func(*paymentcryptography.Options),
) (*paymentcryptography.ListKeysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*paymentcryptography.ListKeysOutput), args.Error(1)
}

func (m *mockPaymentCryptographyKeyClient) ListTagsForResource(ctx context.Context,
	params *paymentcryptography.ListTagsForResourceInput, _ ...func(*paymentcryptography.Options),
) (*paymentcryptography.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*paymentcryptography.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPaymentCryptographyKeyClient) DeleteKey(ctx context.Context,
	params *paymentcryptography.DeleteKeyInput, _ ...func(*paymentcryptography.Options),
) (*paymentcryptography.DeleteKeyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*paymentcryptography.DeleteKeyOutput), args.Error(1)
}

func Test_Mock_PaymentCryptographyKey_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPaymentCryptographyKeyClient)

	mockSvc.On("ListKeys", mock.Anything, mock.MatchedBy(func(in *paymentcryptography.ListKeysInput) bool {
		return in.NextToken == nil
	})).Return(&paymentcryptography.ListKeysOutput{
		Keys: []paymentcryptographytypes.KeySummary{
			{
				KeyArn:             ptr.String("arn-1"),
				KeyState:           paymentcryptographytypes.KeyStateCreateComplete,
				Enabled:            ptr.Bool(true),
				Exportable:         ptr.Bool(true),
				KeyCheckValue:      ptr.String("keycheckvalue-1"),
				MultiRegionKeyType: paymentcryptographytypes.MultiRegionKeyTypePrimary,
				PrimaryRegion:      ptr.String("us-east-2"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListKeys", mock.Anything, mock.MatchedBy(func(in *paymentcryptography.ListKeysInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&paymentcryptography.ListKeysOutput{
		Keys: []paymentcryptographytypes.KeySummary{
			{
				KeyArn:             ptr.String("arn-2"),
				KeyState:           paymentcryptographytypes.KeyStateCreateComplete,
				Enabled:            ptr.Bool(true),
				Exportable:         ptr.Bool(true),
				KeyCheckValue:      ptr.String("keycheckvalue-2"),
				MultiRegionKeyType: paymentcryptographytypes.MultiRegionKeyTypePrimary,
				PrimaryRegion:      ptr.String("us-east-2"),
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &paymentcryptography.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&paymentcryptography.ListTagsForResourceOutput{
		Tags: []paymentcryptographytypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &paymentcryptography.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&paymentcryptography.ListTagsForResourceOutput{
		Tags: []paymentcryptographytypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
	}, nil)

	lister := PaymentCryptographyKeyLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PaymentCryptographyKey)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal(string(paymentcryptographytypes.KeyStateCreateComplete), first.State)
	a.Equal("keycheckvalue-1", ptr.ToString(first.KeyCheckValue))
	a.Equal(string(paymentcryptographytypes.MultiRegionKeyTypePrimary), first.MultiRegionKeyType)
	a.Equal("us-east-2", ptr.ToString(first.PrimaryRegion))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PaymentCryptographyKey)
	a.Equal("arn-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PaymentCryptographyKey_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPaymentCryptographyKeyClient)

	resource := PaymentCryptographyKey{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteKey", mock.Anything, &paymentcryptography.DeleteKeyInput{
		KeyIdentifier:   resource.ARN,
		DeleteKeyInDays: aws.Int32(7),
	}).Return(&paymentcryptography.DeleteKeyOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PaymentCryptographyKey_Properties(t *testing.T) {
	a := assert.New(t)

	resource := PaymentCryptographyKey{
		ARN:                ptr.String("arn-1"),
		State:              string(paymentcryptographytypes.KeyStateCreateComplete),
		Enabled:            ptr.Bool(true),
		Exportable:         ptr.Bool(true),
		KeyCheckValue:      ptr.String("keycheckvalue-1"),
		MultiRegionKeyType: string(paymentcryptographytypes.MultiRegionKeyTypePrimary),
		PrimaryRegion:      ptr.String("us-east-2"),
		Tags:               map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(string(paymentcryptographytypes.KeyStateCreateComplete), props.Get("State"))
	a.Equal("true", props.Get("Enabled"))
	a.Equal("true", props.Get("Exportable"))
	a.Equal("keycheckvalue-1", props.Get("KeyCheckValue"))
	a.Equal(string(paymentcryptographytypes.MultiRegionKeyTypePrimary), props.Get("MultiRegionKeyType"))
	a.Equal("us-east-2", props.Get("PrimaryRegion"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PaymentCryptographyKey_String(t *testing.T) {
	a := assert.New(t)

	resource := PaymentCryptographyKey{
		ARN: ptr.String("arn-1"),
	}

	a.Equal("arn-1", resource.String())
}

func Test_PaymentCryptographyKey_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PaymentCryptographyKey
		expectErr bool
	}{
		{
			name:      "PaymentCryptographyKey active",
			resource:  PaymentCryptographyKey{State: string(paymentcryptographytypes.KeyStateCreateComplete)},
			expectErr: false,
		},
		{
			name:      "PaymentCryptographyKey delete pending",
			resource:  PaymentCryptographyKey{State: string(paymentcryptographytypes.KeyStateDeletePending)},
			expectErr: true,
		},
		{
			name:      "PaymentCryptographyKey delete complete",
			resource:  PaymentCryptographyKey{State: string(paymentcryptographytypes.KeyStateDeleteComplete)},
			expectErr: true,
		},
		{
			name:      "PaymentCryptographyKey replica",
			resource:  PaymentCryptographyKey{MultiRegionKeyType: string(paymentcryptographytypes.MultiRegionKeyTypeReplica)},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
