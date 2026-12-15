package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"
	deadlinetypes "github.com/aws/aws-sdk-go-v2/service/deadline/types"
)

type mockDeadlineStorageProfileClient struct {
	mock.Mock
}

func (m *mockDeadlineStorageProfileClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineStorageProfileClient) ListStorageProfiles(ctx context.Context,
	params *deadline.ListStorageProfilesInput, _ ...func(*deadline.Options),
) (*deadline.ListStorageProfilesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListStorageProfilesOutput), args.Error(1)
}

func (m *mockDeadlineStorageProfileClient) DeleteStorageProfile(ctx context.Context,
	params *deadline.DeleteStorageProfileInput, _ ...func(*deadline.Options),
) (*deadline.DeleteStorageProfileOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteStorageProfileOutput), args.Error(1)
}

func Test_DeadlineStorageProfile_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineStorageProfile{
		ID:       ptr.String("dsp-id"),
		FarmID:   ptr.String("dsp-farm-id"),
		Name:     ptr.String("dsp-name"),
		OSFamily: "dsp-os-family",
	}

	props := r.Properties()

	a.Equal("dsp-id", props.Get("ID"))
	a.Equal("dsp-farm-id", props.Get("FarmID"))
	a.Equal("dsp-name", props.Get("Name"))
	a.Equal("dsp-os-family", props.Get("OSFamily"))
}

func Test_DeadlineStorageProfile_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineStorageProfile{
		Name: ptr.String("dsp-name-string"),
	}

	a.Equal("dsp-name-string", r.String())
}

func Test_Mock_DeadlineStorageProfile_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineStorageProfileClient)

	r := &DeadlineStorageProfile{
		svc:    mockSvc,
		ID:     ptr.String("dsp-id-remove"),
		FarmID: ptr.String("dsp-farm-id-remove"),
	}

	mockSvc.On("DeleteStorageProfile", mock.Anything, &deadline.DeleteStorageProfileInput{
		FarmId:           ptr.String("dsp-farm-id-remove"),
		StorageProfileId: ptr.String("dsp-id-remove"),
	}).Return(&deadline.DeleteStorageProfileOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineStorageProfile_List(t *testing.T) {
	a := assert.New(t)
	parentID := "dsp-parent"

	mockSvc := new(mockDeadlineStorageProfileClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListStorageProfilesInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListStorageProfilesInput) bool {
		return aws.ToString(in.NextToken) == "dsp-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListStorageProfilesOutput{
		StorageProfiles: []deadlinetypes.StorageProfileSummary{
			{
				StorageProfileId: ptr.String("dsp-id-0"),
				DisplayName:      ptr.String("dsp-name-0"),
				OsFamily:         "dsp-os-family-0",
			},
		},
		NextToken: ptr.String("dsp-page-2"),
	}
	mockSvc.On("ListStorageProfiles", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListStorageProfilesOutput{
		StorageProfiles: []deadlinetypes.StorageProfileSummary{
			{
				StorageProfileId: ptr.String("dsp-id-1"),
				DisplayName:      ptr.String("dsp-name-1"),
				OsFamily:         "dsp-os-family-1",
			},
		},
	}
	mockSvc.On("ListStorageProfiles", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineStorageProfileLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineStorageProfile)
	a.Equal("dsp-id-0", aws.ToString(r.ID))
	a.Equal("dsp-name-0", aws.ToString(r.Name))
	a.Equal("dsp-os-family-0", r.OSFamily)
	a.Equal(parentID, aws.ToString(r.FarmID))

	r = resources[1].(*DeadlineStorageProfile)
	a.Equal("dsp-id-1", aws.ToString(r.ID))
	a.Equal("dsp-name-1", aws.ToString(r.Name))
	a.Equal("dsp-os-family-1", r.OSFamily)
	a.Equal(parentID, aws.ToString(r.FarmID))

	mockSvc.AssertExpectations(t)
}
