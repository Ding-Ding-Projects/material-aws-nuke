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

type mockMailManagerRelayClient struct {
	mock.Mock
}

func (m *mockMailManagerRelayClient) ListRelays(ctx context.Context,
	params *mailmanager.ListRelaysInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListRelaysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListRelaysOutput), args.Error(1)
}

func (m *mockMailManagerRelayClient) DeleteRelay(ctx context.Context,
	params *mailmanager.DeleteRelayInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteRelayOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteRelayOutput), args.Error(1)
}

func Test_Mock_MailManagerRelay_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMailManagerRelayClient)

	mockSvc.On("ListRelays", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListRelaysInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListRelaysOutput{
		Relays: []mailmanagertypes.Relay{
			{
				RelayId:               ptr.String("id-1"),
				RelayName:             ptr.String("name-1"),
				LastModifiedTimestamp: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRelays", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListRelaysInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListRelaysOutput{
		Relays: []mailmanagertypes.Relay{
			{
				RelayId:               ptr.String("id-2"),
				RelayName:             ptr.String("name-2"),
				LastModifiedTimestamp: &testTime,
			},
		},
	}, nil).Once()

	lister := MailManagerRelayLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerRelay)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))

	second := resources[1].(*MailManagerRelay)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerRelay_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerRelayClient)

	resource := MailManagerRelay{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteRelay", mock.Anything, &mailmanager.DeleteRelayInput{
		RelayId: resource.ID,
	}).Return(&mailmanager.DeleteRelayOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerRelay_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MailManagerRelay{
		ID:             ptr.String("id-1"),
		Name:           ptr.String("name-1"),
		LastModifiedAt: &testTime,
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastModifiedAt"))
}

func Test_MailManagerRelay_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerRelay{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MailManagerRelay_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerRelay{}
	a.Equal([]string{
		MailManagerRuleSetResource,
	}, resource.DependsOn())
}
