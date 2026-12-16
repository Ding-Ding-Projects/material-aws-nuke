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

type mockMailManagerAddonSubscriptionClient struct {
	mock.Mock
}

func (m *mockMailManagerAddonSubscriptionClient) ListAddonSubscriptions(ctx context.Context,
	params *mailmanager.ListAddonSubscriptionsInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListAddonSubscriptionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListAddonSubscriptionsOutput), args.Error(1)
}

func (m *mockMailManagerAddonSubscriptionClient) ListTagsForResource(ctx context.Context,
	params *mailmanager.ListTagsForResourceInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMailManagerAddonSubscriptionClient) DeleteAddonSubscription(ctx context.Context,
	params *mailmanager.DeleteAddonSubscriptionInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteAddonSubscriptionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteAddonSubscriptionOutput), args.Error(1)
}

func Test_Mock_MailManagerAddonSubscription_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMailManagerAddonSubscriptionClient)

	mockSvc.On("ListAddonSubscriptions", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListAddonSubscriptionsInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListAddonSubscriptionsOutput{
		AddonSubscriptions: []mailmanagertypes.AddonSubscription{
			{
				AddonSubscriptionId:  ptr.String("id-1"),
				AddonSubscriptionArn: ptr.String("arn-1"),
				AddonName:            ptr.String("addonname-1"),
				CreatedTimestamp:     &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAddonSubscriptions", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListAddonSubscriptionsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListAddonSubscriptionsOutput{
		AddonSubscriptions: []mailmanagertypes.AddonSubscription{
			{
				AddonSubscriptionId:  ptr.String("id-2"),
				AddonSubscriptionArn: ptr.String("arn-2"),
				AddonName:            ptr.String("addonname-2"),
				CreatedTimestamp:     &testTime,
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

	lister := MailManagerAddonSubscriptionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerAddonSubscription)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("addonname-1", ptr.ToString(first.AddonName))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MailManagerAddonSubscription)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerAddonSubscription_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerAddonSubscriptionClient)

	resource := MailManagerAddonSubscription{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteAddonSubscription", mock.Anything, &mailmanager.DeleteAddonSubscriptionInput{
		AddonSubscriptionId: resource.ID,
	}).Return(&mailmanager.DeleteAddonSubscriptionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerAddonSubscription_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MailManagerAddonSubscription{
		ID:        ptr.String("id-1"),
		ARN:       ptr.String("arn-1"),
		AddonName: ptr.String("addonname-1"),
		CreatedAt: &testTime,
		Tags:      map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("addonname-1", props.Get("AddonName"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MailManagerAddonSubscription_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerAddonSubscription{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}

func Test_MailManagerAddonSubscription_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerAddonSubscription{}
	a.Equal([]string{
		MailManagerAddonInstanceResource,
	}, resource.DependsOn())
}
