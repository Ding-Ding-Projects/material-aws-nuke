package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkidentity"
	chimesdkidentitytypes "github.com/aws/aws-sdk-go-v2/service/chimesdkidentity/types"
)

type mockChimeSDKIdentityAppInstanceClient struct {
	mock.Mock
}

func (m *mockChimeSDKIdentityAppInstanceClient) ListAppInstances(ctx context.Context,
	params *chimesdkidentity.ListAppInstancesInput,
	_ ...func(*chimesdkidentity.Options)) (*chimesdkidentity.ListAppInstancesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkidentity.ListAppInstancesOutput), args.Error(1)
}

func (m *mockChimeSDKIdentityAppInstanceClient) DeleteAppInstance(ctx context.Context,
	params *chimesdkidentity.DeleteAppInstanceInput,
	_ ...func(*chimesdkidentity.Options)) (*chimesdkidentity.DeleteAppInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkidentity.DeleteAppInstanceOutput), args.Error(1)
}

func Test_Mock_ChimeSDKIdentityAppInstance_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKIdentityAppInstanceClient)

	mockSvc.On("ListAppInstances", mock.Anything, mock.MatchedBy(func(in *chimesdkidentity.ListAppInstancesInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkidentity.ListAppInstancesOutput{
		AppInstances: []chimesdkidentitytypes.AppInstanceSummary{
			{AppInstanceArn: ptr.String("arn:aws:chime:us-east-1:123456789012:app-instance/ai-1"), Name: ptr.String("support-chat"),
				Metadata: ptr.String("prod")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAppInstances", mock.Anything, mock.MatchedBy(func(in *chimesdkidentity.ListAppInstancesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkidentity.ListAppInstancesOutput{
		AppInstances: []chimesdkidentitytypes.AppInstanceSummary{
			{AppInstanceArn: ptr.String("arn:aws:chime:us-east-1:123456789012:app-instance/ai-2"), Name: ptr.String("sales-chat")},
		},
	}, nil).Once()

	lister := ChimeSDKIdentityAppInstanceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("support-chat", resources[0].(*ChimeSDKIdentityAppInstance).String())
	a.Equal("sales-chat", resources[1].(*ChimeSDKIdentityAppInstance).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKIdentityAppInstance_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKIdentityAppInstanceClient)

	mockSvc.On("DeleteAppInstance", mock.Anything, &chimesdkidentity.DeleteAppInstanceInput{
		AppInstanceArn: ptr.String("arn:aws:chime:us-east-1:123456789012:app-instance/ai-1"),
	}).Return(&chimesdkidentity.DeleteAppInstanceOutput{}, nil)

	r := ChimeSDKIdentityAppInstance{svc: mockSvc, ARN: ptr.String("arn:aws:chime:us-east-1:123456789012:app-instance/ai-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKIdentityAppInstance_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKIdentityAppInstance{
		ARN:      ptr.String("arn:aws:chime:us-east-1:123456789012:app-instance/ai-1"),
		Name:     ptr.String("support-chat"),
		Metadata: ptr.String("prod"),
	}

	props := r.Properties()
	a.Equal("arn:aws:chime:us-east-1:123456789012:app-instance/ai-1", props.Get("ARN"))
	a.Equal("support-chat", props.Get("Name"))
	a.Equal("prod", props.Get("Metadata"))
	a.Equal("support-chat", r.String())
}
