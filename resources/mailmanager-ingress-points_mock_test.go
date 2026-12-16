package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mailmanager"
	mailmanagertypes "github.com/aws/aws-sdk-go-v2/service/mailmanager/types"
)

type mockMailManagerIngressPointClient struct {
	mock.Mock
}

func (m *mockMailManagerIngressPointClient) ListIngressPoints(ctx context.Context,
	params *mailmanager.ListIngressPointsInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListIngressPointsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListIngressPointsOutput), args.Error(1)
}

func (m *mockMailManagerIngressPointClient) DeleteIngressPoint(ctx context.Context,
	params *mailmanager.DeleteIngressPointInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteIngressPointOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteIngressPointOutput), args.Error(1)
}

func Test_Mock_MailManagerIngressPoint_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerIngressPointClient)

	mockSvc.On("ListIngressPoints", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListIngressPointsInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListIngressPointsOutput{
		IngressPoints: []mailmanagertypes.IngressPoint{
			{
				IngressPointId:   ptr.String("id-1"),
				IngressPointName: ptr.String("name-1"),
				Status:           mailmanagertypes.IngressPointStatusActive,
				Type:             mailmanagertypes.IngressPointTypeOpen,
				RuleSetId:        ptr.String("rulesetid-1"),
				TrafficPolicyId:  ptr.String("trafficpolicyid-1"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListIngressPoints", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListIngressPointsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListIngressPointsOutput{
		IngressPoints: []mailmanagertypes.IngressPoint{
			{
				IngressPointId:   ptr.String("id-2"),
				IngressPointName: ptr.String("name-2"),
				Status:           mailmanagertypes.IngressPointStatusActive,
				Type:             mailmanagertypes.IngressPointTypeOpen,
				RuleSetId:        ptr.String("rulesetid-2"),
				TrafficPolicyId:  ptr.String("trafficpolicyid-2"),
			},
		},
	}, nil).Once()

	lister := MailManagerIngressPointLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerIngressPoint)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mailmanagertypes.IngressPointStatusActive), first.Status)
	a.Equal(string(mailmanagertypes.IngressPointTypeOpen), first.Type)
	a.Equal("rulesetid-1", ptr.ToString(first.RuleSetID))
	a.Equal("trafficpolicyid-1", ptr.ToString(first.TrafficPolicyID))

	second := resources[1].(*MailManagerIngressPoint)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerIngressPoint_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerIngressPointClient)

	resource := MailManagerIngressPoint{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteIngressPoint", mock.Anything, &mailmanager.DeleteIngressPointInput{
		IngressPointId: resource.ID,
	}).Return(&mailmanager.DeleteIngressPointOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerIngressPoint_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerIngressPoint{
		ID:              ptr.String("id-1"),
		Name:            ptr.String("name-1"),
		Status:          string(mailmanagertypes.IngressPointStatusActive),
		Type:            string(mailmanagertypes.IngressPointTypeOpen),
		RuleSetID:       ptr.String("rulesetid-1"),
		TrafficPolicyID: ptr.String("trafficpolicyid-1"),
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mailmanagertypes.IngressPointStatusActive), props.Get("Status"))
	a.Equal(string(mailmanagertypes.IngressPointTypeOpen), props.Get("Type"))
	a.Equal("rulesetid-1", props.Get("RuleSetID"))
	a.Equal("trafficpolicyid-1", props.Get("TrafficPolicyID"))
}

func Test_MailManagerIngressPoint_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerIngressPoint{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MailManagerIngressPoint_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MailManagerIngressPoint
		expectErr bool
	}{
		{
			name:      "MailManagerIngressPoint active",
			resource:  MailManagerIngressPoint{Status: string(mailmanagertypes.IngressPointStatusActive)},
			expectErr: false,
		},
		{
			name:      "MailManagerIngressPoint deprovisioning",
			resource:  MailManagerIngressPoint{Status: string(mailmanagertypes.IngressPointStatusDeprovisioning)},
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
