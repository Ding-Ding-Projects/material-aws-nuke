package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/internetmonitor"
	internetmonitortypes "github.com/aws/aws-sdk-go-v2/service/internetmonitor/types"
)

type mockInternetMonitorMonitorClient struct {
	mock.Mock
}

func (m *mockInternetMonitorMonitorClient) ListMonitors(
	ctx context.Context, params *internetmonitor.ListMonitorsInput, _ ...func(*internetmonitor.Options),
) (*internetmonitor.ListMonitorsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*internetmonitor.ListMonitorsOutput), args.Error(1)
}

func (m *mockInternetMonitorMonitorClient) UpdateMonitor(
	ctx context.Context, params *internetmonitor.UpdateMonitorInput, _ ...func(*internetmonitor.Options),
) (*internetmonitor.UpdateMonitorOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*internetmonitor.UpdateMonitorOutput), args.Error(1)
}

func (m *mockInternetMonitorMonitorClient) DeleteMonitor(
	ctx context.Context, params *internetmonitor.DeleteMonitorInput, _ ...func(*internetmonitor.Options),
) (*internetmonitor.DeleteMonitorOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*internetmonitor.DeleteMonitorOutput), args.Error(1)
}

func Test_Mock_InternetMonitorMonitor_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockInternetMonitorMonitorClient)
	firstPage := mock.MatchedBy(func(in *internetmonitor.ListMonitorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *internetmonitor.ListMonitorsInput) bool {
		return ptr.ToString(in.NextToken) == "InternetMonitorMonitor-page-2"
	})

	page1 := &internetmonitor.ListMonitorsOutput{
		Monitors: []internetmonitortypes.Monitor{{
			MonitorName:      ptr.String("test-name"),
			MonitorArn:       ptr.String("test-arn"),
			Status:           internetmonitortypes.MonitorConfigStateInactive,
			ProcessingStatus: internetmonitortypes.MonitorProcessingStatusCodeOk,
		}},
		NextToken: ptr.String("InternetMonitorMonitor-page-2"),
	}
	page2 := &internetmonitor.ListMonitorsOutput{
		Monitors: []internetmonitortypes.Monitor{{
			MonitorName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListMonitors", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListMonitors", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := InternetMonitorMonitorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*InternetMonitorMonitor)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(internetmonitortypes.MonitorConfigStateInactive), first.Status)
	a.Equal(string(internetmonitortypes.MonitorProcessingStatusCodeOk), first.ProcessingStatus)

	second := resources[1].(*InternetMonitorMonitor)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_InternetMonitorMonitor_Properties(t *testing.T) {
	a := assert.New(t)
	resource := InternetMonitorMonitor{
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(internetmonitortypes.MonitorConfigStateInactive),
		ProcessingStatus: string(internetmonitortypes.MonitorProcessingStatusCodeOk),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(internetmonitortypes.MonitorConfigStateInactive), props.Get("Status"))
	a.Equal(string(internetmonitortypes.MonitorProcessingStatusCodeOk), props.Get("ProcessingStatus"))

	a.Equal("test-name", resource.String())
}

func Test_Mock_InternetMonitorMonitor_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockInternetMonitorMonitorClient)
	resource := InternetMonitorMonitor{svc: mockSvc, Name: ptr.String("my-monitor"),
		Status: string(internetmonitortypes.MonitorConfigStateInactive)}

	mockSvc.On("DeleteMonitor", mock.Anything, &internetmonitor.DeleteMonitorInput{
		MonitorName: ptr.String("my-monitor"),
	}).Return(&internetmonitor.DeleteMonitorOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "UpdateMonitor", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_InternetMonitorMonitor_Remove_Active(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockInternetMonitorMonitorClient)
	resource := InternetMonitorMonitor{svc: mockSvc, Name: ptr.String("my-monitor"),
		Status: string(internetmonitortypes.MonitorConfigStateActive)}

	mockSvc.On("UpdateMonitor", mock.Anything, &internetmonitor.UpdateMonitorInput{
		MonitorName: ptr.String("my-monitor"),
		Status:      internetmonitortypes.MonitorConfigStateInactive,
	}).Return(&internetmonitor.UpdateMonitorOutput{}, nil).Once()
	mockSvc.On("DeleteMonitor", mock.Anything, &internetmonitor.DeleteMonitorInput{
		MonitorName: ptr.String("my-monitor"),
	}).Return(&internetmonitor.DeleteMonitorOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	a.Equal(string(internetmonitortypes.MonitorConfigStateInactive), resource.Status)
	mockSvc.AssertExpectations(t)
}
