package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/location"
	locationtypes "github.com/aws/aws-sdk-go-v2/service/location/types"
)

type mockLocationKeyClient struct {
	mock.Mock
}

func (m *mockLocationKeyClient) ListKeys(
	ctx context.Context, params *location.ListKeysInput, _ ...func(*location.Options),
) (*location.ListKeysOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.ListKeysOutput), args.Error(1)
}

func (m *mockLocationKeyClient) DeleteKey(
	ctx context.Context, params *location.DeleteKeyInput, _ ...func(*location.Options),
) (*location.DeleteKeyOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.DeleteKeyOutput), args.Error(1)
}

func Test_Mock_LocationKey_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationKeyClient)
	firstPage := mock.MatchedBy(func(in *location.ListKeysInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *location.ListKeysInput) bool {
		return ptr.ToString(in.NextToken) == "LocationKey-page-2"
	})

	page1 := &location.ListKeysOutput{
		Entries: []locationtypes.ListKeysResponseEntry{{
			KeyName:     ptr.String("test-name"),
			Description: ptr.String("test-description"),
			ExpireTime:  ptr.Time(now),
			CreateTime:  ptr.Time(now),
			UpdateTime:  ptr.Time(now),
		}},
		NextToken: ptr.String("LocationKey-page-2"),
	}
	page2 := &location.ListKeysOutput{
		Entries: []locationtypes.ListKeysResponseEntry{{
			KeyName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListKeys", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListKeys", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LocationKeyLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LocationKey)
	a.Equal("test-name", *first.Name)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.ExpiresAt)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LocationKey)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LocationKey_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationKeyClient)
	resource := LocationKey{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		ExpiresAt:   ptr.Time(now),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteKey", mock.Anything, &location.DeleteKeyInput{
		KeyName:     resource.Name,
		ForceDelete: ptr.Bool(true),
	}).Return(&location.DeleteKeyOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LocationKey_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LocationKey{
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		ExpiresAt:   ptr.Time(now),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal(now.Format(time.RFC3339), props.Get("ExpiresAt"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(now.Format(time.RFC3339), props.Get("UpdatedAt"))

	a.Equal("test-name", resource.String())
}
