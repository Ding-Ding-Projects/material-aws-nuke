package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/greengrassv2"
	greengrassv2types "github.com/aws/aws-sdk-go-v2/service/greengrassv2/types"
)

type mockGreengrassV2DeploymentClient struct {
	mock.Mock
}

func (m *mockGreengrassV2DeploymentClient) ListDeployments(
	ctx context.Context, params *greengrassv2.ListDeploymentsInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.ListDeploymentsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.ListDeploymentsOutput), args.Error(1)
}

func (m *mockGreengrassV2DeploymentClient) CancelDeployment(
	ctx context.Context, params *greengrassv2.CancelDeploymentInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.CancelDeploymentOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.CancelDeploymentOutput), args.Error(1)
}

func (m *mockGreengrassV2DeploymentClient) DeleteDeployment(
	ctx context.Context, params *greengrassv2.DeleteDeploymentInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.DeleteDeploymentOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.DeleteDeploymentOutput), args.Error(1)
}

func Test_Mock_GreengrassV2Deployment_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockGreengrassV2DeploymentClient)
	firstPage := mock.MatchedBy(func(in *greengrassv2.ListDeploymentsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrassv2.ListDeploymentsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassV2Deployment-page-2"
	})

	page1 := &greengrassv2.ListDeploymentsOutput{
		Deployments: []greengrassv2types.Deployment{{
			DeploymentId:      ptr.String("test-id"),
			DeploymentName:    ptr.String("test-name"),
			DeploymentStatus:  greengrassv2types.DeploymentStatusCompleted,
			TargetArn:         ptr.String("test-target-arn"),
			RevisionId:        ptr.String("test-revision-id"),
			CreationTimestamp: ptr.Time(now),
		}},
		NextToken: ptr.String("GreengrassV2Deployment-page-2"),
	}
	page2 := &greengrassv2.ListDeploymentsOutput{
		Deployments: []greengrassv2types.Deployment{{
			DeploymentId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListDeployments", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDeployments", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassV2DeploymentLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassV2Deployment)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal(string(greengrassv2types.DeploymentStatusCompleted), first.Status)
	a.Equal("test-target-arn", *first.TargetARN)
	a.Equal("test-revision-id", *first.RevisionID)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*GreengrassV2Deployment)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassV2Deployment_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := GreengrassV2Deployment{
		ID:         ptr.String("test-id"),
		Name:       ptr.String("test-name"),
		Status:     string(greengrassv2types.DeploymentStatusCompleted),
		TargetARN:  ptr.String("test-target-arn"),
		RevisionID: ptr.String("test-revision-id"),
		CreatedAt:  ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal(string(greengrassv2types.DeploymentStatusCompleted), props.Get("Status"))
	a.Equal("test-target-arn", props.Get("TargetARN"))
	a.Equal("test-revision-id", props.Get("RevisionID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-id", resource.String())
}

func Test_Mock_GreengrassV2Deployment_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassV2DeploymentClient)
	resource := GreengrassV2Deployment{svc: mockSvc, ID: ptr.String("deployment-id"),
		Status: string(greengrassv2types.DeploymentStatusCompleted)}

	mockSvc.On("DeleteDeployment", mock.Anything, &greengrassv2.DeleteDeploymentInput{
		DeploymentId: ptr.String("deployment-id"),
	}).Return(&greengrassv2.DeleteDeploymentOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "CancelDeployment", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassV2Deployment_Remove_Active(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassV2DeploymentClient)
	resource := GreengrassV2Deployment{svc: mockSvc, ID: ptr.String("deployment-id"),
		Status: string(greengrassv2types.DeploymentStatusActive)}

	mockSvc.On("CancelDeployment", mock.Anything, &greengrassv2.CancelDeploymentInput{
		DeploymentId: ptr.String("deployment-id"),
	}).Return(&greengrassv2.CancelDeploymentOutput{}, nil).Once()
	mockSvc.On("DeleteDeployment", mock.Anything, &greengrassv2.DeleteDeploymentInput{
		DeploymentId: ptr.String("deployment-id"),
	}).Return(&greengrassv2.DeleteDeploymentOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	a.Equal(string(greengrassv2types.DeploymentStatusCanceled), resource.Status)
	mockSvc.AssertExpectations(t)
}
