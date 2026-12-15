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

type mockDeadlineLicenseEndpointClient struct {
	mock.Mock
}

func (m *mockDeadlineLicenseEndpointClient) ListLicenseEndpoints(ctx context.Context,
	params *deadline.ListLicenseEndpointsInput, _ ...func(*deadline.Options),
) (*deadline.ListLicenseEndpointsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListLicenseEndpointsOutput), args.Error(1)
}

func (m *mockDeadlineLicenseEndpointClient) DeleteLicenseEndpoint(ctx context.Context,
	params *deadline.DeleteLicenseEndpointInput, _ ...func(*deadline.Options),
) (*deadline.DeleteLicenseEndpointOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteLicenseEndpointOutput), args.Error(1)
}

func Test_DeadlineLicenseEndpoint_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineLicenseEndpoint{
		ID:     ptr.String("dle-id"),
		VpcID:  ptr.String("dle-vpc-id"),
		Status: "dle-status",
	}

	props := r.Properties()

	a.Equal("dle-id", props.Get("ID"))
	a.Equal("dle-vpc-id", props.Get("VpcID"))
	a.Equal("dle-status", props.Get("Status"))
}

func Test_DeadlineLicenseEndpoint_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineLicenseEndpoint{
		ID: ptr.String("dle-id-string"),
	}

	a.Equal("dle-id-string", r.String())
}

func Test_Mock_DeadlineLicenseEndpoint_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineLicenseEndpointClient)

	r := &DeadlineLicenseEndpoint{
		svc: mockSvc,
		ID:  ptr.String("dle-id-remove"),
	}

	mockSvc.On("DeleteLicenseEndpoint", mock.Anything, &deadline.DeleteLicenseEndpointInput{
		LicenseEndpointId: ptr.String("dle-id-remove"),
	}).Return(&deadline.DeleteLicenseEndpointOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineLicenseEndpoint_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineLicenseEndpointClient)

	firstPage := mock.MatchedBy(func(in *deadline.ListLicenseEndpointsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListLicenseEndpointsInput) bool {
		return aws.ToString(in.NextToken) == "dle-page-2"
	})

	page1 := &deadline.ListLicenseEndpointsOutput{
		LicenseEndpoints: []deadlinetypes.LicenseEndpointSummary{
			{
				LicenseEndpointId: ptr.String("dle-id-0"),
				VpcId:             ptr.String("dle-vpc-id-0"),
				Status:            "dle-status-0",
			},
		},
		NextToken: ptr.String("dle-page-2"),
	}
	mockSvc.On("ListLicenseEndpoints", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListLicenseEndpointsOutput{
		LicenseEndpoints: []deadlinetypes.LicenseEndpointSummary{
			{
				LicenseEndpointId: ptr.String("dle-id-1"),
				VpcId:             ptr.String("dle-vpc-id-1"),
				Status:            "dle-status-1",
			},
		},
	}
	mockSvc.On("ListLicenseEndpoints", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineLicenseEndpointLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineLicenseEndpoint)
	a.Equal("dle-id-0", aws.ToString(r.ID))
	a.Equal("dle-vpc-id-0", aws.ToString(r.VpcID))
	a.Equal("dle-status-0", r.Status)

	r = resources[1].(*DeadlineLicenseEndpoint)
	a.Equal("dle-id-1", aws.ToString(r.ID))
	a.Equal("dle-vpc-id-1", aws.ToString(r.VpcID))
	a.Equal("dle-status-1", r.Status)

	mockSvc.AssertExpectations(t)
}
