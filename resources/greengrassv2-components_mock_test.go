package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/greengrassv2"
	greengrassv2types "github.com/aws/aws-sdk-go-v2/service/greengrassv2/types"
)

type mockGreengrassV2ComponentClient struct {
	mock.Mock
}

func (m *mockGreengrassV2ComponentClient) ListComponents(
	ctx context.Context, params *greengrassv2.ListComponentsInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.ListComponentsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.ListComponentsOutput), args.Error(1)
}

func (m *mockGreengrassV2ComponentClient) ListComponentVersions(
	ctx context.Context, params *greengrassv2.ListComponentVersionsInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.ListComponentVersionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.ListComponentVersionsOutput), args.Error(1)
}

func (m *mockGreengrassV2ComponentClient) DeleteComponent(
	ctx context.Context, params *greengrassv2.DeleteComponentInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.DeleteComponentOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.DeleteComponentOutput), args.Error(1)
}

func Test_Mock_GreengrassV2Component_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassV2ComponentClient)
	resource := GreengrassV2Component{
		svc:     mockSvc,
		Name:    ptr.String("test-name"),
		Version: ptr.String("1.0.0"),
		ARN:     ptr.String("test-arn"),
	}

	mockSvc.On("DeleteComponent", mock.Anything, &greengrassv2.DeleteComponentInput{
		Arn: resource.ARN,
	}).Return(&greengrassv2.DeleteComponentOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassV2Component_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GreengrassV2Component{
		Name:    ptr.String("test-name"),
		Version: ptr.String("1.0.0"),
		ARN:     ptr.String("test-arn"),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("1.0.0", props.Get("Version"))
	a.Equal("test-arn", props.Get("ARN"))

	a.Equal("test-name:1.0.0", resource.String())
}

func Test_Mock_GreengrassV2Component_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGreengrassV2ComponentClient)

	componentArn := "arn:aws:greengrass:us-east-2:012345678901:components:com.example.Hello"

	mockSvc.On("ListComponents", mock.Anything, mock.MatchedBy(func(in *greengrassv2.ListComponentsInput) bool {
		return in.Scope == greengrassv2types.ComponentVisibilityScopePrivate && in.NextToken == nil
	})).Return(&greengrassv2.ListComponentsOutput{
		Components: []greengrassv2types.Component{{Arn: ptr.String(componentArn), ComponentName: ptr.String("com.example.Hello")}},
		NextToken:  ptr.String("GreengrassV2Component-page-2"),
	}, nil).Once()
	mockSvc.On("ListComponents", mock.Anything, mock.MatchedBy(func(in *greengrassv2.ListComponentsInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassV2Component-page-2"
	})).Return(&greengrassv2.ListComponentsOutput{}, nil).Once()

	mockSvc.On("ListComponentVersions", mock.Anything, mock.MatchedBy(func(in *greengrassv2.ListComponentVersionsInput) bool {
		return ptr.ToString(in.Arn) == componentArn && in.NextToken == nil
	})).Return(&greengrassv2.ListComponentVersionsOutput{
		ComponentVersions: []greengrassv2types.ComponentVersionListItem{{
			Arn:              ptr.String(componentArn + ":versions:1.0.0"),
			ComponentName:    ptr.String("com.example.Hello"),
			ComponentVersion: ptr.String("1.0.0"),
		}},
		NextToken: ptr.String("versions-2"),
	}, nil).Once()
	mockSvc.On("ListComponentVersions", mock.Anything, mock.MatchedBy(func(in *greengrassv2.ListComponentVersionsInput) bool {
		return ptr.ToString(in.NextToken) == "versions-2"
	})).Return(&greengrassv2.ListComponentVersionsOutput{
		ComponentVersions: []greengrassv2types.ComponentVersionListItem{{
			Arn:              ptr.String(componentArn + ":versions:2.0.0"),
			ComponentName:    ptr.String("com.example.Hello"),
			ComponentVersion: ptr.String("2.0.0"),
		}},
	}, nil).Once()

	lister := GreengrassV2ComponentLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("com.example.Hello:1.0.0", resources[0].(*GreengrassV2Component).String())
	a.Equal(componentArn+":versions:2.0.0", *resources[1].(*GreengrassV2Component).ARN)
	mockSvc.AssertExpectations(t)
}
