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

type mockMailManagerAddressListClient struct {
	mock.Mock
}

func (m *mockMailManagerAddressListClient) ListAddressLists(ctx context.Context,
	params *mailmanager.ListAddressListsInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListAddressListsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListAddressListsOutput), args.Error(1)
}

func (m *mockMailManagerAddressListClient) ListTagsForResource(ctx context.Context,
	params *mailmanager.ListTagsForResourceInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMailManagerAddressListClient) DeleteAddressList(ctx context.Context,
	params *mailmanager.DeleteAddressListInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteAddressListOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteAddressListOutput), args.Error(1)
}

func Test_Mock_MailManagerAddressList_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMailManagerAddressListClient)

	mockSvc.On("ListAddressLists", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListAddressListsInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListAddressListsOutput{
		AddressLists: []mailmanagertypes.AddressList{
			{
				AddressListId:        ptr.String("id-1"),
				AddressListName:      ptr.String("name-1"),
				AddressListArn:       ptr.String("arn-1"),
				CreatedTimestamp:     &testTime,
				LastUpdatedTimestamp: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAddressLists", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListAddressListsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListAddressListsOutput{
		AddressLists: []mailmanagertypes.AddressList{
			{
				AddressListId:        ptr.String("id-2"),
				AddressListName:      ptr.String("name-2"),
				AddressListArn:       ptr.String("arn-2"),
				CreatedTimestamp:     &testTime,
				LastUpdatedTimestamp: &testTime,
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

	lister := MailManagerAddressListLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerAddressList)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MailManagerAddressList)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerAddressList_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerAddressListClient)

	resource := MailManagerAddressList{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteAddressList", mock.Anything, &mailmanager.DeleteAddressListInput{
		AddressListId: resource.ID,
	}).Return(&mailmanager.DeleteAddressListOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerAddressList_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MailManagerAddressList{
		ID:            ptr.String("id-1"),
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MailManagerAddressList_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerAddressList{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MailManagerAddressList_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerAddressList{}
	a.Equal([]string{
		MailManagerRuleSetResource,
		MailManagerTrafficPolicyResource,
	}, resource.DependsOn())
}
