package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workmail"
	workmailtypes "github.com/aws/aws-sdk-go-v2/service/workmail/types"

	libsettings "github.com/ekristen/libnuke/pkg/settings"
)

type mockWorkMailOrganizationClient struct {
	mock.Mock
}

func (m *mockWorkMailOrganizationClient) ListOrganizations(ctx context.Context,
	params *workmail.ListOrganizationsInput, _ ...func(*workmail.Options)) (*workmail.ListOrganizationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workmail.ListOrganizationsOutput), args.Error(1)
}

func (m *mockWorkMailOrganizationClient) DeleteOrganization(ctx context.Context,
	params *workmail.DeleteOrganizationInput, _ ...func(*workmail.Options)) (*workmail.DeleteOrganizationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workmail.DeleteOrganizationOutput), args.Error(1)
}

func Test_Mock_WorkMailOrganization_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkMailOrganizationClient)

	mockSvc.On("ListOrganizations", mock.Anything,
		mock.MatchedBy(func(in *workmail.ListOrganizationsInput) bool { return in.NextToken == nil })).
		Return(&workmail.ListOrganizationsOutput{
			OrganizationSummaries: []workmailtypes.OrganizationSummary{
				{OrganizationId: ptr.String("m-1"), Alias: ptr.String("one"), State: ptr.String("Active")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListOrganizations", mock.Anything,
		mock.MatchedBy(func(in *workmail.ListOrganizationsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workmail.ListOrganizationsOutput{
			OrganizationSummaries: []workmailtypes.OrganizationSummary{
				{OrganizationId: ptr.String("m-2"), State: ptr.String("Deleted")},
			},
		}, nil).Once()

	lister := WorkMailOrganizationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WorkMailOrganization).String())
	a.Nil(resources[0].(*WorkMailOrganization).Filter())
	// An organization without an alias falls back to its ID.
	a.Equal("m-2", resources[1].(*WorkMailOrganization).String())
	a.NotNil(resources[1].(*WorkMailOrganization).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkMailOrganization_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkMailOrganizationClient)

	mockSvc.On("DeleteOrganization", mock.Anything, &workmail.DeleteOrganizationInput{
		OrganizationId:  ptr.String("m-1"),
		DeleteDirectory: false,
		ForceDelete:     true,
	}).Return(&workmail.DeleteOrganizationOutput{}, nil)

	r := WorkMailOrganization{svc: mockSvc, ID: ptr.String("m-1"), Alias: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkMailOrganization_Remove_DeleteDirectory(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkMailOrganizationClient)

	mockSvc.On("DeleteOrganization", mock.Anything, &workmail.DeleteOrganizationInput{
		OrganizationId:  ptr.String("m-1"),
		DeleteDirectory: true,
		ForceDelete:     true,
	}).Return(&workmail.DeleteOrganizationOutput{}, nil)

	r := WorkMailOrganization{svc: mockSvc, ID: ptr.String("m-1"), Alias: ptr.String("one")}
	r.Settings(&libsettings.Setting{"DeleteDirectory": true})
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkMailOrganization_Properties(t *testing.T) {
	a := assert.New(t)

	r := WorkMailOrganization{
		ID:                ptr.String("m-1"),
		Alias:             ptr.String("one"),
		DefaultMailDomain: ptr.String("one.awsapps.com"),
		State:             ptr.String("Active"),
	}

	props := r.Properties()
	a.Equal("m-1", props.Get("ID"))
	a.Equal("one", props.Get("Alias"))
	a.Equal("one.awsapps.com", props.Get("DefaultMailDomain"))
	a.Equal("Active", props.Get("State"))
	a.Equal("one", r.String())
}

func Test_Mock_WorkMailOrganization_Filter(t *testing.T) {
	a := assert.New(t)

	a.Nil((&WorkMailOrganization{State: ptr.String("Active")}).Filter())
	a.Nil((&WorkMailOrganization{}).Filter())
	a.NotNil((&WorkMailOrganization{State: ptr.String("Deleting")}).Filter())
	a.NotNil((&WorkMailOrganization{State: ptr.String("Deleted")}).Filter())
}
