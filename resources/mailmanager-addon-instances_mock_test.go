package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mailmanager"
	mailmanagertypes "github.com/aws/aws-sdk-go-v2/service/mailmanager/types"
)

type mockMailManagerAddonInstanceClient struct {
	mock.Mock
}

func (m *mockMailManagerAddonInstanceClient) ListAddonInstances(ctx context.Context,
	params *mailmanager.ListAddonInstancesInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListAddonInstancesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListAddonInstancesOutput), args.Error(1)
}

func (m *mockMailManagerAddonInstanceClient) ListTagsForResource(ctx context.Context,
	params *mailmanager.ListTagsForResourceInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMailManagerAddonInstanceClient) DeleteAddonInstance(ctx context.Context,
	params *mailmanager.DeleteAddonInstanceInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteAddonInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteAddonInstanceOutput), args.Error(1)
}

func Test_Mock_MailManagerAddonInstance_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMailManagerAddonInstanceClient)

	mockSvc.On("ListAddonInstances", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListAddonInstancesInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListAddonInstancesOutput{
		AddonInstances: []mailmanagertypes.AddonInstance{
			{
				AddonInstanceId:     ptr.String("id-1"),
				AddonInstanceArn:    ptr.String("arn-1"),
				AddonName:           ptr.String("addonname-1"),
				AddonSubscriptionId: ptr.String("addonsubscriptionid-1"),
				CreatedTimestamp:    &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAddonInstances", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListAddonInstancesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListAddonInstancesOutput{
		AddonInstances: []mailmanagertypes.AddonInstance{
			{
				AddonInstanceId:     ptr.String("id-2"),
				AddonInstanceArn:    ptr.String("arn-2"),
				AddonName:           ptr.String("addonname-2"),
				AddonSubscriptionId: ptr.String("addonsubscriptionid-2"),
				CreatedTimestamp:    &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &mailmanager.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&mailmanager.ListTagsForResourceOutput{
		Tags: []mailmanagertypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &mailmanager.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&mailmanager.ListTagsForResourceOutput{
		Tags: []mailmanagertypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
	}, nil)

	lister := MailManagerAddonInstanceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerAddonInstance)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("addonname-1", ptr.ToString(first.AddonName))
	a.Equal("addonsubscriptionid-1", ptr.ToString(first.AddonSubscriptionID))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MailManagerAddonInstance)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerAddonInstance_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerAddonInstanceClient)

	resource := MailManagerAddonInstance{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteAddonInstance", mock.Anything, &mailmanager.DeleteAddonInstanceInput{
		AddonInstanceId: resource.ID,
	}).Return(&mailmanager.DeleteAddonInstanceOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerAddonInstance_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MailManagerAddonInstance{
		ID:                  ptr.String("id-1"),
		ARN:                 ptr.String("arn-1"),
		AddonName:           ptr.String("addonname-1"),
		AddonSubscriptionID: ptr.String("addonsubscriptionid-1"),
		CreatedAt:           &testTime,
		Tags:                map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("addonname-1", props.Get("AddonName"))
	a.Equal("addonsubscriptionid-1", props.Get("AddonSubscriptionID"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MailManagerAddonInstance_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerAddonInstance{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}

func Test_MailManagerAddonInstance_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerAddonInstance{}
	a.Equal([]string{
		MailManagerRuleSetResource,
		MailManagerTrafficPolicyResource,
	}, resource.DependsOn())
}
