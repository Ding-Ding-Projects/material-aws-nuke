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

type mockMailManagerArchiveClient struct {
	mock.Mock
}

func (m *mockMailManagerArchiveClient) ListArchives(ctx context.Context,
	params *mailmanager.ListArchivesInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListArchivesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListArchivesOutput), args.Error(1)
}

func (m *mockMailManagerArchiveClient) DeleteArchive(ctx context.Context,
	params *mailmanager.DeleteArchiveInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteArchiveOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteArchiveOutput), args.Error(1)
}

func Test_Mock_MailManagerArchive_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMailManagerArchiveClient)

	mockSvc.On("ListArchives", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListArchivesInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListArchivesOutput{
		Archives: []mailmanagertypes.Archive{
			{
				ArchiveId:            ptr.String("id-1"),
				ArchiveName:          ptr.String("name-1"),
				ArchiveState:         mailmanagertypes.ArchiveStateActive,
				LastUpdatedTimestamp: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListArchives", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListArchivesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListArchivesOutput{
		Archives: []mailmanagertypes.Archive{
			{
				ArchiveId:            ptr.String("id-2"),
				ArchiveName:          ptr.String("name-2"),
				ArchiveState:         mailmanagertypes.ArchiveStateActive,
				LastUpdatedTimestamp: &testTime,
			},
		},
	}, nil).Once()

	lister := MailManagerArchiveLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerArchive)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mailmanagertypes.ArchiveStateActive), first.State)

	second := resources[1].(*MailManagerArchive)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerArchive_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerArchiveClient)

	resource := MailManagerArchive{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteArchive", mock.Anything, &mailmanager.DeleteArchiveInput{
		ArchiveId: resource.ID,
	}).Return(&mailmanager.DeleteArchiveOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerArchive_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MailManagerArchive{
		ID:            ptr.String("id-1"),
		Name:          ptr.String("name-1"),
		State:         string(mailmanagertypes.ArchiveStateActive),
		LastUpdatedAt: &testTime,
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mailmanagertypes.ArchiveStateActive), props.Get("State"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
}

func Test_MailManagerArchive_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerArchive{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MailManagerArchive_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MailManagerArchive
		expectErr bool
	}{
		{
			name:      "MailManagerArchive active",
			resource:  MailManagerArchive{State: string(mailmanagertypes.ArchiveStateActive)},
			expectErr: false,
		},
		{
			name:      "MailManagerArchive pending deletion",
			resource:  MailManagerArchive{State: string(mailmanagertypes.ArchiveStatePendingDeletion)},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func Test_MailManagerArchive_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerArchive{}
	a.Equal([]string{
		MailManagerRuleSetResource,
	}, resource.DependsOn())
}
