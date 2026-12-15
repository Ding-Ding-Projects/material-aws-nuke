package resources

import (
	"context"
	"errors"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"
	greengrasstypes "github.com/aws/aws-sdk-go-v2/service/greengrass/types"
)

type mockGreengrassGroupClient struct {
	mock.Mock
}

func (m *mockGreengrassGroupClient) ListGroups(
	ctx context.Context, params *greengrass.ListGroupsInput, _ ...func(*greengrass.Options),
) (*greengrass.ListGroupsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.ListGroupsOutput), args.Error(1)
}

func (m *mockGreengrassGroupClient) ResetDeployments(
	ctx context.Context, params *greengrass.ResetDeploymentsInput, _ ...func(*greengrass.Options),
) (*greengrass.ResetDeploymentsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.ResetDeploymentsOutput), args.Error(1)
}

func (m *mockGreengrassGroupClient) DeleteGroup(
	ctx context.Context, params *greengrass.DeleteGroupInput, _ ...func(*greengrass.Options),
) (*greengrass.DeleteGroupOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrass.DeleteGroupOutput), args.Error(1)
}

func Test_Mock_GreengrassGroup_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassGroupClient)
	firstPage := mock.MatchedBy(func(in *greengrass.ListGroupsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrass.ListGroupsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassGroup-page-2"
	})

	page1 := &greengrass.ListGroupsOutput{
		Groups: []greengrasstypes.GroupInformation{{
			Id:                ptr.String("group-id"),
			Name:              ptr.String("test-name"),
			Arn:               ptr.String("test-arn"),
			LatestVersion:     ptr.String("test-latest-version"),
			CreationTimestamp: ptr.String("2024-01-01T00:00:00.000Z"),
		}},
		NextToken: ptr.String("GreengrassGroup-page-2"),
	}
	page2 := &greengrass.ListGroupsOutput{
		Groups: []greengrasstypes.GroupInformation{{
			Id: ptr.String("group-id-2"),
		}},
	}

	mockSvc.On("ListGroups", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListGroups", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassGroup)
	a.Equal("group-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-latest-version", *first.LatestVersion)
	a.Equal("2024-01-01T00:00:00.000Z", *first.CreatedAt)

	second := resources[1].(*GreengrassGroup)
	a.Equal("group-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassGroup_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GreengrassGroup{
		ID:            ptr.String("group-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		LatestVersion: ptr.String("test-latest-version"),
		CreatedAt:     ptr.String("2024-01-01T00:00:00.000Z"),
	}

	props := resource.Properties()
	a.Equal("group-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-latest-version", props.Get("LatestVersion"))
	a.Equal("2024-01-01T00:00:00.000Z", props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}

func Test_Mock_GreengrassGroup_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassGroupClient)
	resource := GreengrassGroup{
		svc:           mockSvc,
		ID:            ptr.String("group-id"),
		Name:          ptr.String("test-name"),
		LatestVersion: ptr.String("version-1"),
	}

	mockSvc.On("ResetDeployments", mock.Anything, &greengrass.ResetDeploymentsInput{
		GroupId: ptr.String("group-id"),
		Force:   ptr.Bool(true),
	}).Return(&greengrass.ResetDeploymentsOutput{}, nil)
	mockSvc.On("DeleteGroup", mock.Anything, &greengrass.DeleteGroupInput{
		GroupId: ptr.String("group-id"),
	}).Return(&greengrass.DeleteGroupOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassGroup_Remove_NeverDeployed(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassGroupClient)
	resource := GreengrassGroup{
		svc:           mockSvc,
		ID:            ptr.String("group-id"),
		LatestVersion: ptr.String("version-1"),
	}

	mockSvc.On("ResetDeployments", mock.Anything, mock.Anything).
		Return(nil, errors.New("BadRequestException: group has not been deployed"))
	mockSvc.On("DeleteGroup", mock.Anything, &greengrass.DeleteGroupInput{
		GroupId: ptr.String("group-id"),
	}).Return(&greengrass.DeleteGroupOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	a.Equal("group-id", resource.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassGroup_Remove_NoVersion(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassGroupClient)
	resource := GreengrassGroup{svc: mockSvc, ID: ptr.String("group-id")}

	mockSvc.On("DeleteGroup", mock.Anything, &greengrass.DeleteGroupInput{
		GroupId: ptr.String("group-id"),
	}).Return(&greengrass.DeleteGroupOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "ResetDeployments", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}
