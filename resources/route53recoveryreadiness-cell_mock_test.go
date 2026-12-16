package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness"
	readinesstypes "github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness/types"
)

type mockRoute53RecoveryReadinessClient struct {
	mock.Mock
}

func (m *mockRoute53RecoveryReadinessClient) ListCells(ctx context.Context,
	params *route53recoveryreadiness.ListCellsInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListCellsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.ListCellsOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) ListReadinessChecks(ctx context.Context,
	params *route53recoveryreadiness.ListReadinessChecksInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListReadinessChecksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.ListReadinessChecksOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) ListRecoveryGroups(ctx context.Context,
	params *route53recoveryreadiness.ListRecoveryGroupsInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListRecoveryGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.ListRecoveryGroupsOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) ListResourceSets(ctx context.Context,
	params *route53recoveryreadiness.ListResourceSetsInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListResourceSetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.ListResourceSetsOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) ListCrossAccountAuthorizations(ctx context.Context,
	params *route53recoveryreadiness.ListCrossAccountAuthorizationsInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListCrossAccountAuthorizationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.ListCrossAccountAuthorizationsOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) DeleteCell(ctx context.Context,
	params *route53recoveryreadiness.DeleteCellInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteCellOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.DeleteCellOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) DeleteReadinessCheck(ctx context.Context,
	params *route53recoveryreadiness.DeleteReadinessCheckInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteReadinessCheckOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.DeleteReadinessCheckOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) DeleteRecoveryGroup(ctx context.Context,
	params *route53recoveryreadiness.DeleteRecoveryGroupInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteRecoveryGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.DeleteRecoveryGroupOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) DeleteResourceSet(ctx context.Context,
	params *route53recoveryreadiness.DeleteResourceSetInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteResourceSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.DeleteResourceSetOutput), args.Error(1)
}

func (m *mockRoute53RecoveryReadinessClient) DeleteCrossAccountAuthorization(ctx context.Context,
	params *route53recoveryreadiness.DeleteCrossAccountAuthorizationInput,
	_ ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteCrossAccountAuthorizationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*route53recoveryreadiness.DeleteCrossAccountAuthorizationOutput), args.Error(1)
}

func Test_Mock_Route53RecoveryReadinessCell_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("ListCells", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListCellsInput) bool { return in.NextToken == nil })).
		Return(&route53recoveryreadiness.ListCellsOutput{
			Cells: []readinesstypes.CellOutput{
				{CellArn: ptr.String("arn:cell/one"), CellName: ptr.String("one"), Tags: map[string]string{"Env": "test"}},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListCells", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListCellsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoveryreadiness.ListCellsOutput{
			Cells: []readinesstypes.CellOutput{{CellArn: ptr.String("arn:cell/two"), CellName: ptr.String("two")}},
		}, nil).Once()

	lister := Route53RecoveryReadinessCellLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*Route53RecoveryReadinessCell).String())
	a.Equal("test", resources[0].(*Route53RecoveryReadinessCell).Tags["Env"])
	a.Equal("two", resources[1].(*Route53RecoveryReadinessCell).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessCell_List_OtherRegion(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	lister := Route53RecoveryReadinessCellLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 0)
	mockSvc.AssertNotCalled(t, "ListCells", mock.Anything, mock.Anything)
}

func Test_Mock_Route53RecoveryReadinessCell_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("DeleteCell", mock.Anything, &route53recoveryreadiness.DeleteCellInput{
		CellName: ptr.String("one"),
	}).Return(&route53recoveryreadiness.DeleteCellOutput{}, nil)

	r := Route53RecoveryReadinessCell{svc: mockSvc, ARN: ptr.String("arn:cell/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessCell_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryReadinessCell{ARN: ptr.String("arn:cell/one"), Name: ptr.String("one"),
		Tags: map[string]string{"Env": "test"}}

	props := r.Properties()
	a.Equal("arn:cell/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("one", r.String())
}
