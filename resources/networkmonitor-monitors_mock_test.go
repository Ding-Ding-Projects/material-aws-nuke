package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/networkmonitor"
	networkmonitortypes "github.com/aws/aws-sdk-go-v2/service/networkmonitor/types"
)

type mockNetworkMonitorMonitorClient struct {
	mock.Mock
}

func (m *mockNetworkMonitorMonitorClient) ListMonitors(ctx context.Context,
	params *networkmonitor.ListMonitorsInput, _ ...func(*networkmonitor.Options),
) (*networkmonitor.ListMonitorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*networkmonitor.ListMonitorsOutput), args.Error(1)
}

func (m *mockNetworkMonitorMonitorClient) DeleteMonitor(ctx context.Context,
	params *networkmonitor.DeleteMonitorInput, _ ...func(*networkmonitor.Options),
) (*networkmonitor.DeleteMonitorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*networkmonitor.DeleteMonitorOutput), args.Error(1)
}

func (m *mockNetworkMonitorMonitorClient) GetMonitor(ctx context.Context,
	params *networkmonitor.GetMonitorInput, _ ...func(*networkmonitor.Options),
) (*networkmonitor.GetMonitorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*networkmonitor.GetMonitorOutput), args.Error(1)
}

func (m *mockNetworkMonitorMonitorClient) DeleteProbe(ctx context.Context,
	params *networkmonitor.DeleteProbeInput, _ ...func(*networkmonitor.Options),
) (*networkmonitor.DeleteProbeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*networkmonitor.DeleteProbeOutput), args.Error(1)
}

func Test_Mock_NetworkMonitorMonitor_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockNetworkMonitorMonitorClient)

	mockSvc.On("ListMonitors", mock.Anything, mock.MatchedBy(func(in *networkmonitor.ListMonitorsInput) bool {
		return in.NextToken == nil
	})).Return(&networkmonitor.ListMonitorsOutput{
		Monitors: []networkmonitortypes.MonitorSummary{
			{
				MonitorName: ptr.String("name-1"),
				MonitorArn:  ptr.String("arn-1"),
				State:       networkmonitortypes.MonitorStateActive,
				Tags:        map[string]string{"Environment": "test"},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListMonitors", mock.Anything, mock.MatchedBy(func(in *networkmonitor.ListMonitorsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&networkmonitor.ListMonitorsOutput{
		Monitors: []networkmonitortypes.MonitorSummary{
			{
				MonitorName: ptr.String("name-2"),
				MonitorArn:  ptr.String("arn-2"),
				State:       networkmonitortypes.MonitorStateActive,
				Tags:        map[string]string{"Environment": "test"},
			},
		},
	}, nil).Once()

	lister := NetworkMonitorMonitorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*NetworkMonitorMonitor)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal(string(networkmonitortypes.MonitorStateActive), first.State)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*NetworkMonitorMonitor)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_NetworkMonitorMonitor_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockNetworkMonitorMonitorClient)

	resource := NetworkMonitorMonitor{
		svc:  mockSvc,
		Name: ptr.String("name-1"),
	}

	mockSvc.On("GetMonitor", mock.Anything, &networkmonitor.GetMonitorInput{
		MonitorName: resource.Name,
	}).Return(&networkmonitor.GetMonitorOutput{
		MonitorName: resource.Name,
		Probes: []networkmonitortypes.Probe{
			{ProbeId: ptr.String("probe-1"), State: networkmonitortypes.ProbeStateActive},
			{ProbeId: ptr.String("probe-2"), State: networkmonitortypes.ProbeStateDeleting},
		},
	}, nil)

	mockSvc.On("DeleteProbe", mock.Anything, &networkmonitor.DeleteProbeInput{
		MonitorName: resource.Name,
		ProbeId:     ptr.String("probe-1"),
	}).Return(&networkmonitor.DeleteProbeOutput{}, nil).Once()

	mockSvc.On("DeleteMonitor", mock.Anything, &networkmonitor.DeleteMonitorInput{
		MonitorName: resource.Name,
	}).Return(&networkmonitor.DeleteMonitorOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
	mockSvc.AssertNumberOfCalls(t, "DeleteProbe", 1)
}

func Test_NetworkMonitorMonitor_Properties(t *testing.T) {
	a := assert.New(t)

	resource := NetworkMonitorMonitor{
		Name:  ptr.String("name-1"),
		ARN:   ptr.String("arn-1"),
		State: string(networkmonitortypes.MonitorStateActive),
		Tags:  map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(string(networkmonitortypes.MonitorStateActive), props.Get("State"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_NetworkMonitorMonitor_String(t *testing.T) {
	a := assert.New(t)

	resource := NetworkMonitorMonitor{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_NetworkMonitorMonitor_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  NetworkMonitorMonitor
		expectErr bool
	}{
		{
			name:      "NetworkMonitorMonitor active",
			resource:  NetworkMonitorMonitor{State: string(networkmonitortypes.MonitorStateActive)},
			expectErr: false,
		},
		{
			name:      "NetworkMonitorMonitor deleting",
			resource:  NetworkMonitorMonitor{State: string(networkmonitortypes.MonitorStateDeleting)},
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
