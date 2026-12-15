package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"
	deadlinetypes "github.com/aws/aws-sdk-go-v2/service/deadline/types"
)

type mockDeadlineMonitorClient struct {
	mock.Mock
}

func (m *mockDeadlineMonitorClient) ListMonitors(ctx context.Context,
	params *deadline.ListMonitorsInput, _ ...func(*deadline.Options),
) (*deadline.ListMonitorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListMonitorsOutput), args.Error(1)
}

func (m *mockDeadlineMonitorClient) DeleteMonitor(ctx context.Context,
	params *deadline.DeleteMonitorInput, _ ...func(*deadline.Options),
) (*deadline.DeleteMonitorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteMonitorOutput), args.Error(1)
}

func Test_DeadlineMonitor_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineMonitor{
		ID:        ptr.String("dm-id"),
		Name:      ptr.String("dm-name"),
		Subdomain: ptr.String("dm-subdomain"),
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("dm-id", props.Get("ID"))
	a.Equal("dm-name", props.Get("Name"))
	a.Equal("dm-subdomain", props.Get("Subdomain"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineMonitor_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineMonitor{
		Name: ptr.String("dm-name-string"),
	}

	a.Equal("dm-name-string", r.String())
}

func Test_Mock_DeadlineMonitor_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineMonitorClient)

	r := &DeadlineMonitor{
		svc: mockSvc,
		ID:  ptr.String("dm-id-remove"),
	}

	mockSvc.On("DeleteMonitor", mock.Anything, &deadline.DeleteMonitorInput{
		MonitorId: ptr.String("dm-id-remove"),
	}).Return(&deadline.DeleteMonitorOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineMonitor_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineMonitorClient)

	firstPage := mock.MatchedBy(func(in *deadline.ListMonitorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListMonitorsInput) bool {
		return aws.ToString(in.NextToken) == "dm-page-2"
	})

	page1 := &deadline.ListMonitorsOutput{
		Monitors: []deadlinetypes.MonitorSummary{
			{
				MonitorId:   ptr.String("dm-id-0"),
				DisplayName: ptr.String("dm-name-0"),
				Subdomain:   ptr.String("dm-subdomain-0"),
				CreatedAt:   &now,
			},
		},
		NextToken: ptr.String("dm-page-2"),
	}
	mockSvc.On("ListMonitors", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListMonitorsOutput{
		Monitors: []deadlinetypes.MonitorSummary{
			{
				MonitorId:   ptr.String("dm-id-1"),
				DisplayName: ptr.String("dm-name-1"),
				Subdomain:   ptr.String("dm-subdomain-1"),
				CreatedAt:   &now,
			},
		},
	}
	mockSvc.On("ListMonitors", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineMonitorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineMonitor)
	a.Equal("dm-id-0", aws.ToString(r.ID))
	a.Equal("dm-name-0", aws.ToString(r.Name))
	a.Equal("dm-subdomain-0", aws.ToString(r.Subdomain))
	a.Equal(now, *r.CreatedAt)

	r = resources[1].(*DeadlineMonitor)
	a.Equal("dm-id-1", aws.ToString(r.ID))
	a.Equal("dm-name-1", aws.ToString(r.Name))
	a.Equal("dm-subdomain-1", aws.ToString(r.Subdomain))
	a.Equal(now, *r.CreatedAt)

	mockSvc.AssertExpectations(t)
}
