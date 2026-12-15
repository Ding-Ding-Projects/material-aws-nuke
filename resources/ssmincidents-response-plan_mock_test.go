package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ssmincidents"
	ssmincidentstypes "github.com/aws/aws-sdk-go-v2/service/ssmincidents/types"
)

type mockSSMIncidentsClient struct {
	mock.Mock
}

func (m *mockSSMIncidentsClient) ListResponsePlans(ctx context.Context, params *ssmincidents.ListResponsePlansInput,
	_ ...func(*ssmincidents.Options)) (*ssmincidents.ListResponsePlansOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmincidents.ListResponsePlansOutput), args.Error(1)
}

func (m *mockSSMIncidentsClient) DeleteResponsePlan(ctx context.Context, params *ssmincidents.DeleteResponsePlanInput,
	_ ...func(*ssmincidents.Options)) (*ssmincidents.DeleteResponsePlanOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmincidents.DeleteResponsePlanOutput), args.Error(1)
}

func (m *mockSSMIncidentsClient) ListReplicationSets(ctx context.Context, params *ssmincidents.ListReplicationSetsInput,
	_ ...func(*ssmincidents.Options)) (*ssmincidents.ListReplicationSetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmincidents.ListReplicationSetsOutput), args.Error(1)
}

func (m *mockSSMIncidentsClient) GetReplicationSet(ctx context.Context, params *ssmincidents.GetReplicationSetInput,
	_ ...func(*ssmincidents.Options)) (*ssmincidents.GetReplicationSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmincidents.GetReplicationSetOutput), args.Error(1)
}

func (m *mockSSMIncidentsClient) UpdateDeletionProtection(ctx context.Context, params *ssmincidents.UpdateDeletionProtectionInput,
	_ ...func(*ssmincidents.Options)) (*ssmincidents.UpdateDeletionProtectionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmincidents.UpdateDeletionProtectionOutput), args.Error(1)
}

func (m *mockSSMIncidentsClient) DeleteReplicationSet(ctx context.Context, params *ssmincidents.DeleteReplicationSetInput,
	_ ...func(*ssmincidents.Options)) (*ssmincidents.DeleteReplicationSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmincidents.DeleteReplicationSetOutput), args.Error(1)
}

func Test_Mock_SSMIncidentsResponsePlan_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMIncidentsClient)

	mockSvc.On("ListResponsePlans", mock.Anything,
		mock.MatchedBy(func(in *ssmincidents.ListResponsePlansInput) bool { return in.NextToken == nil })).
		Return(&ssmincidents.ListResponsePlansOutput{
			ResponsePlanSummaries: []ssmincidentstypes.ResponsePlanSummary{
				{Arn: ptr.String("arn:plan/one"), Name: ptr.String("one")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListResponsePlans", mock.Anything,
		mock.MatchedBy(func(in *ssmincidents.ListResponsePlansInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&ssmincidents.ListResponsePlansOutput{
			ResponsePlanSummaries: []ssmincidentstypes.ResponsePlanSummary{
				{Arn: ptr.String("arn:plan/two"), Name: ptr.String("two")},
			},
		}, nil).Once()

	lister := SSMIncidentsResponsePlanLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*SSMIncidentsResponsePlan).String())
	a.Equal("two", resources[1].(*SSMIncidentsResponsePlan).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMIncidentsResponsePlan_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMIncidentsClient)

	mockSvc.On("DeleteResponsePlan", mock.Anything, &ssmincidents.DeleteResponsePlanInput{
		Arn: ptr.String("arn:plan/one"),
	}).Return(&ssmincidents.DeleteResponsePlanOutput{}, nil)

	r := SSMIncidentsResponsePlan{svc: mockSvc, ARN: ptr.String("arn:plan/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMIncidentsResponsePlan_Properties(t *testing.T) {
	a := assert.New(t)

	r := SSMIncidentsResponsePlan{ARN: ptr.String("arn:plan/one"), Name: ptr.String("one"),
		DisplayName: ptr.String("Plan One")}

	props := r.Properties()
	a.Equal("arn:plan/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("Plan One", props.Get("DisplayName"))
	a.Equal("one", r.String())
}
