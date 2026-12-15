package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	chimesdkvoicetypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"
)

type mockChimeSDKVoiceConnectorGroupClient struct {
	mock.Mock
}

func (m *mockChimeSDKVoiceConnectorGroupClient) ListVoiceConnectorGroups(ctx context.Context,
	params *chimesdkvoice.ListVoiceConnectorGroupsInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListVoiceConnectorGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.ListVoiceConnectorGroupsOutput), args.Error(1)
}

func (m *mockChimeSDKVoiceConnectorGroupClient) UpdateVoiceConnectorGroup(ctx context.Context,
	params *chimesdkvoice.UpdateVoiceConnectorGroupInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.UpdateVoiceConnectorGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.UpdateVoiceConnectorGroupOutput), args.Error(1)
}

func (m *mockChimeSDKVoiceConnectorGroupClient) DeleteVoiceConnectorGroup(ctx context.Context,
	params *chimesdkvoice.DeleteVoiceConnectorGroupInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteVoiceConnectorGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DeleteVoiceConnectorGroupOutput), args.Error(1)
}

func Test_Mock_ChimeSDKVoiceConnectorGroup_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceConnectorGroupClient)

	mockSvc.On("ListVoiceConnectorGroups", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListVoiceConnectorGroupsInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkvoice.ListVoiceConnectorGroupsOutput{
		VoiceConnectorGroups: []chimesdkvoicetypes.VoiceConnectorGroup{
			{VoiceConnectorGroupId: ptr.String("vcg-1"), Name: ptr.String("failover"),
				VoiceConnectorItems: []chimesdkvoicetypes.VoiceConnectorItem{
					{VoiceConnectorId: ptr.String("vc-1"), Priority: ptr.Int32(1)},
					{VoiceConnectorId: ptr.String("vc-2"), Priority: ptr.Int32(2)},
				}},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListVoiceConnectorGroups", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListVoiceConnectorGroupsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkvoice.ListVoiceConnectorGroupsOutput{
		VoiceConnectorGroups: []chimesdkvoicetypes.VoiceConnectorGroup{
			{VoiceConnectorGroupId: ptr.String("vcg-2"), Name: ptr.String("empty")},
		},
	}, nil).Once()

	lister := ChimeSDKVoiceConnectorGroupLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("failover", resources[0].(*ChimeSDKVoiceConnectorGroup).String())
	a.Equal(2, resources[0].(*ChimeSDKVoiceConnectorGroup).VoiceConnectorCount)
	a.Equal(0, resources[1].(*ChimeSDKVoiceConnectorGroup).VoiceConnectorCount)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceConnectorGroup_Remove_WithItems(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceConnectorGroupClient)

	mockSvc.On("UpdateVoiceConnectorGroup", mock.Anything, &chimesdkvoice.UpdateVoiceConnectorGroupInput{
		VoiceConnectorGroupId: ptr.String("vcg-1"),
		Name:                  ptr.String("failover"),
		VoiceConnectorItems:   []chimesdkvoicetypes.VoiceConnectorItem{},
	}).Return(&chimesdkvoice.UpdateVoiceConnectorGroupOutput{}, nil).Once()

	mockSvc.On("DeleteVoiceConnectorGroup", mock.Anything, &chimesdkvoice.DeleteVoiceConnectorGroupInput{
		VoiceConnectorGroupId: ptr.String("vcg-1"),
	}).Return(&chimesdkvoice.DeleteVoiceConnectorGroupOutput{}, nil).Once()

	r := ChimeSDKVoiceConnectorGroup{svc: mockSvc, ID: ptr.String("vcg-1"), Name: ptr.String("failover"), VoiceConnectorCount: 2}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceConnectorGroup_Remove_Empty(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceConnectorGroupClient)

	mockSvc.On("DeleteVoiceConnectorGroup", mock.Anything, &chimesdkvoice.DeleteVoiceConnectorGroupInput{
		VoiceConnectorGroupId: ptr.String("vcg-2"),
	}).Return(&chimesdkvoice.DeleteVoiceConnectorGroupOutput{}, nil).Once()

	r := ChimeSDKVoiceConnectorGroup{svc: mockSvc, ID: ptr.String("vcg-2"), Name: ptr.String("empty")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "UpdateVoiceConnectorGroup", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKVoiceConnectorGroup_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKVoiceConnectorGroup{
		ID:                  ptr.String("vcg-1"),
		ARN:                 ptr.String("arn:aws:chime:us-east-1:123456789012:vcg/vcg-1"),
		Name:                ptr.String("failover"),
		VoiceConnectorCount: 2,
	}

	props := r.Properties()
	a.Equal("vcg-1", props.Get("ID"))
	a.Equal("arn:aws:chime:us-east-1:123456789012:vcg/vcg-1", props.Get("ARN"))
	a.Equal("failover", props.Get("Name"))
	a.Equal("2", props.Get("VoiceConnectorCount"))
	a.Equal("failover", r.String())
}
