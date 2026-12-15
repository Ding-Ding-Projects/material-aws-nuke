package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workspacesthinclient"
	thinclienttypes "github.com/aws/aws-sdk-go-v2/service/workspacesthinclient/types"
)

type mockWorkSpacesThinClientEnvironmentClient struct {
	mock.Mock
}

func (m *mockWorkSpacesThinClientEnvironmentClient) ListEnvironments(ctx context.Context,
	params *workspacesthinclient.ListEnvironmentsInput,
	_ ...func(*workspacesthinclient.Options)) (*workspacesthinclient.ListEnvironmentsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesthinclient.ListEnvironmentsOutput), args.Error(1)
}

func (m *mockWorkSpacesThinClientEnvironmentClient) DeleteEnvironment(ctx context.Context,
	params *workspacesthinclient.DeleteEnvironmentInput,
	_ ...func(*workspacesthinclient.Options)) (*workspacesthinclient.DeleteEnvironmentOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesthinclient.DeleteEnvironmentOutput), args.Error(1)
}

func Test_Mock_WorkSpacesThinClientEnvironment_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesThinClientEnvironmentClient)

	mockSvc.On("ListEnvironments", mock.Anything, mock.MatchedBy(func(in *workspacesthinclient.ListEnvironmentsInput) bool {
		return in.NextToken == nil
	})).Return(&workspacesthinclient.ListEnvironmentsOutput{
		Environments: []thinclienttypes.EnvironmentSummary{
			{Id: ptr.String("env-1"), Name: ptr.String("front-desk"), DesktopType: thinclienttypes.DesktopTypeWorkspaces},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListEnvironments", mock.Anything, mock.MatchedBy(func(in *workspacesthinclient.ListEnvironmentsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&workspacesthinclient.ListEnvironmentsOutput{
		Environments: []thinclienttypes.EnvironmentSummary{
			{Id: ptr.String("env-2")},
		},
	}, nil).Once()

	lister := WorkSpacesThinClientEnvironmentLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*WorkSpacesThinClientEnvironment)
	a.Equal("env-1", *first.ID)
	a.Equal("workspaces", first.DesktopType)
	a.Equal("env-2", resources[1].(*WorkSpacesThinClientEnvironment).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesThinClientEnvironment_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesThinClientEnvironmentClient)

	mockSvc.On("DeleteEnvironment", mock.Anything, &workspacesthinclient.DeleteEnvironmentInput{
		Id: ptr.String("env-1"),
	}).Return(&workspacesthinclient.DeleteEnvironmentOutput{}, nil)

	r := WorkSpacesThinClientEnvironment{svc: mockSvc, ID: ptr.String("env-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_WorkSpacesThinClientEnvironment_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WorkSpacesThinClientEnvironment{
		ID:          ptr.String("env-1"),
		Name:        ptr.String("front-desk"),
		ARN:         ptr.String("arn:aws:thinclient:us-east-1:123456789012:environment/env-1"),
		DesktopType: "workspaces",
		CreatedAt:   &now,
	}

	props := r.Properties()
	a.Equal("env-1", props.Get("ID"))
	a.Equal("front-desk", props.Get("Name"))
	a.Equal("arn:aws:thinclient:us-east-1:123456789012:environment/env-1", props.Get("ARN"))
	a.Equal("workspaces", props.Get("DesktopType"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("front-desk", r.String())
}
