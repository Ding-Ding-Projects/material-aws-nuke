package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/braket"
	brakettypes "github.com/aws/aws-sdk-go-v2/service/braket/types"
)

type mockBraketSpendingLimitClient struct {
	mock.Mock
}

func (m *mockBraketSpendingLimitClient) SearchSpendingLimits(ctx context.Context, params *braket.SearchSpendingLimitsInput,
	_ ...func(*braket.Options)) (*braket.SearchSpendingLimitsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*braket.SearchSpendingLimitsOutput), args.Error(1)
}

func (m *mockBraketSpendingLimitClient) DeleteSpendingLimit(ctx context.Context, params *braket.DeleteSpendingLimitInput,
	_ ...func(*braket.Options)) (*braket.DeleteSpendingLimitOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*braket.DeleteSpendingLimitOutput), args.Error(1)
}

func Test_Mock_BraketSpendingLimit_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBraketSpendingLimitClient)

	mockSvc.On("SearchSpendingLimits", mock.Anything, mock.MatchedBy(func(in *braket.SearchSpendingLimitsInput) bool {
		return in.NextToken == nil
	})).Return(&braket.SearchSpendingLimitsOutput{
		SpendingLimits: []brakettypes.SpendingLimitSummary{
			{SpendingLimitArn: ptr.String("arn:aws:braket:us-east-1:123456789012:spending-limit/sl-1"),
				DeviceArn: ptr.String("arn:aws:braket:us-east-1::device/qpu/ionq/Aria-1"), SpendingLimit: ptr.String("500.00")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("SearchSpendingLimits", mock.Anything, mock.MatchedBy(func(in *braket.SearchSpendingLimitsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&braket.SearchSpendingLimitsOutput{
		SpendingLimits: []brakettypes.SpendingLimitSummary{
			{SpendingLimitArn: ptr.String("arn:aws:braket:us-east-1:123456789012:spending-limit/sl-2")},
		},
	}, nil).Once()

	lister := BraketSpendingLimitLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("500.00", *resources[0].(*BraketSpendingLimit).SpendingLimit)
	a.Equal("arn:aws:braket:us-east-1:123456789012:spending-limit/sl-2", resources[1].(*BraketSpendingLimit).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_BraketSpendingLimit_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBraketSpendingLimitClient)

	arn := "arn:aws:braket:us-east-1:123456789012:spending-limit/sl-1"
	mockSvc.On("DeleteSpendingLimit", mock.Anything, &braket.DeleteSpendingLimitInput{
		SpendingLimitArn: ptr.String(arn),
	}).Return(&braket.DeleteSpendingLimitOutput{}, nil)

	r := BraketSpendingLimit{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_BraketSpendingLimit_Properties(t *testing.T) {
	a := assert.New(t)

	r := BraketSpendingLimit{
		ARN:           ptr.String("arn:aws:braket:us-east-1:123456789012:spending-limit/sl-1"),
		DeviceArn:     ptr.String("arn:aws:braket:us-east-1::device/qpu/ionq/Aria-1"),
		SpendingLimit: ptr.String("500.00"),
		Tags:          map[string]string{"Owner": "lab"},
	}

	props := r.Properties()
	a.Equal("arn:aws:braket:us-east-1:123456789012:spending-limit/sl-1", props.Get("ARN"))
	a.Equal("arn:aws:braket:us-east-1::device/qpu/ionq/Aria-1", props.Get("DeviceArn"))
	a.Equal("500.00", props.Get("SpendingLimit"))
	a.Equal("lab", props.Get("tag:Owner"))
	a.Equal("arn:aws:braket:us-east-1:123456789012:spending-limit/sl-1", r.String())
}
