package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"
	lookoutequipmenttypes "github.com/aws/aws-sdk-go-v2/service/lookoutequipment/types"
)

type mockLookoutEquipmentLabelGroupClient struct {
	mock.Mock
}

func (m *mockLookoutEquipmentLabelGroupClient) ListLabelGroups(
	ctx context.Context, params *lookoutequipment.ListLabelGroupsInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.ListLabelGroupsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.ListLabelGroupsOutput), args.Error(1)
}

func (m *mockLookoutEquipmentLabelGroupClient) DeleteLabelGroup(
	ctx context.Context, params *lookoutequipment.DeleteLabelGroupInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.DeleteLabelGroupOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.DeleteLabelGroupOutput), args.Error(1)
}

func Test_Mock_LookoutEquipmentLabelGroup_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLookoutEquipmentLabelGroupClient)
	firstPage := mock.MatchedBy(func(in *lookoutequipment.ListLabelGroupsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lookoutequipment.ListLabelGroupsInput) bool {
		return ptr.ToString(in.NextToken) == "LookoutEquipmentLabelGroup-page-2"
	})

	page1 := &lookoutequipment.ListLabelGroupsOutput{
		LabelGroupSummaries: []lookoutequipmenttypes.LabelGroupSummary{{
			LabelGroupName: ptr.String("test-name"),
			LabelGroupArn:  ptr.String("test-arn"),
			CreatedAt:      ptr.Time(now),
			UpdatedAt:      ptr.Time(now),
		}},
		NextToken: ptr.String("LookoutEquipmentLabelGroup-page-2"),
	}
	page2 := &lookoutequipment.ListLabelGroupsOutput{
		LabelGroupSummaries: []lookoutequipmenttypes.LabelGroupSummary{{
			LabelGroupName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListLabelGroups", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListLabelGroups", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LookoutEquipmentLabelGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LookoutEquipmentLabelGroup)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LookoutEquipmentLabelGroup)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LookoutEquipmentLabelGroup_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLookoutEquipmentLabelGroupClient)
	resource := LookoutEquipmentLabelGroup{
		svc:       mockSvc,
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		CreatedAt: ptr.Time(now),
		UpdatedAt: ptr.Time(now),
	}

	mockSvc.On("DeleteLabelGroup", mock.Anything, &lookoutequipment.DeleteLabelGroupInput{
		LabelGroupName: resource.Name,
	}).Return(&lookoutequipment.DeleteLabelGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LookoutEquipmentLabelGroup_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LookoutEquipmentLabelGroup{
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		CreatedAt: ptr.Time(now),
		UpdatedAt: ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(now.Format(time.RFC3339), props.Get("UpdatedAt"))

	a.Equal("test-name", resource.String())
}
