package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"
	watypes "github.com/aws/aws-sdk-go-v2/service/wellarchitected/types"
)

type mockWellArchitectedClient struct {
	mock.Mock
}

func (m *mockWellArchitectedClient) ListWorkloads(ctx context.Context, params *wellarchitected.ListWorkloadsInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.ListWorkloadsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.ListWorkloadsOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) DeleteWorkload(ctx context.Context, params *wellarchitected.DeleteWorkloadInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.DeleteWorkloadOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.DeleteWorkloadOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) ListLenses(ctx context.Context, params *wellarchitected.ListLensesInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.ListLensesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.ListLensesOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) DeleteLens(ctx context.Context, params *wellarchitected.DeleteLensInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.DeleteLensOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.DeleteLensOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) ListReviewTemplates(ctx context.Context, params *wellarchitected.ListReviewTemplatesInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.ListReviewTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.ListReviewTemplatesOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) DeleteReviewTemplate(ctx context.Context, params *wellarchitected.DeleteReviewTemplateInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.DeleteReviewTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.DeleteReviewTemplateOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) ListProfiles(ctx context.Context, params *wellarchitected.ListProfilesInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.ListProfilesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.ListProfilesOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) DeleteProfile(ctx context.Context, params *wellarchitected.DeleteProfileInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.DeleteProfileOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.DeleteProfileOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) ListAgentProfiles(ctx context.Context, params *wellarchitected.ListAgentProfilesInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.ListAgentProfilesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.ListAgentProfilesOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) UpdateAgentProfile(ctx context.Context, params *wellarchitected.UpdateAgentProfileInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.UpdateAgentProfileOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.UpdateAgentProfileOutput), args.Error(1)
}

func (m *mockWellArchitectedClient) DeleteAgentProfile(ctx context.Context, params *wellarchitected.DeleteAgentProfileInput,
	_ ...func(*wellarchitected.Options)) (*wellarchitected.DeleteAgentProfileOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*wellarchitected.DeleteAgentProfileOutput), args.Error(1)
}

func Test_Mock_WellArchitectedWorkload_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("ListWorkloads", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListWorkloadsInput) bool { return in.NextToken == nil })).
		Return(&wellarchitected.ListWorkloadsOutput{
			WorkloadSummaries: []watypes.WorkloadSummary{
				{WorkloadId: ptr.String("w-1"), WorkloadName: ptr.String("one"), Owner: ptr.String("012345678901")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListWorkloads", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListWorkloadsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&wellarchitected.ListWorkloadsOutput{
			WorkloadSummaries: []watypes.WorkloadSummary{
				{WorkloadId: ptr.String("w-2"), WorkloadName: ptr.String("shared"), Owner: ptr.String("999999999999")},
			},
		}, nil).Once()

	lister := WellArchitectedWorkloadLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WellArchitectedWorkload).String())
	a.Nil(resources[0].(*WellArchitectedWorkload).Filter())
	a.NotNil(resources[1].(*WellArchitectedWorkload).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedWorkload_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("DeleteWorkload", mock.Anything, &wellarchitected.DeleteWorkloadInput{
		WorkloadId: ptr.String("w-1"),
	}).Return(&wellarchitected.DeleteWorkloadOutput{}, nil)

	r := WellArchitectedWorkload{svc: mockSvc, ID: ptr.String("w-1"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedWorkload_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WellArchitectedWorkload{
		ID:                ptr.String("w-1"),
		ARN:               ptr.String("arn:workload/w-1"),
		Name:              ptr.String("one"),
		Owner:             ptr.String("012345678901"),
		ImprovementStatus: "NOT_STARTED",
		UpdatedAt:         &now,
	}

	props := r.Properties()
	a.Equal("w-1", props.Get("ID"))
	a.Equal("arn:workload/w-1", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("012345678901", props.Get("Owner"))
	a.Equal("NOT_STARTED", props.Get("ImprovementStatus"))
	a.Equal(now.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("one", r.String())
}

func Test_Mock_WellArchitectedWorkload_Filter(t *testing.T) {
	a := assert.New(t)
	account := ptr.String("012345678901")

	a.Nil((&WellArchitectedWorkload{accountID: account, Owner: account}).Filter())
	a.NotNil((&WellArchitectedWorkload{accountID: account, Owner: ptr.String("999999999999")}).Filter())
}
