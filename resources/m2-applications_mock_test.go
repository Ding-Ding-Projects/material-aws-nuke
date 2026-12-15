package resources

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/m2"
	m2types "github.com/aws/aws-sdk-go-v2/service/m2/types"
)

type mockM2ApplicationClient struct {
	mock.Mock
}

func (m *mockM2ApplicationClient) ListApplications(
	ctx context.Context, params *m2.ListApplicationsInput, _ ...func(*m2.Options),
) (*m2.ListApplicationsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*m2.ListApplicationsOutput), args.Error(1)
}

func (m *mockM2ApplicationClient) StopApplication(
	ctx context.Context, params *m2.StopApplicationInput, _ ...func(*m2.Options),
) (*m2.StopApplicationOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*m2.StopApplicationOutput), args.Error(1)
}

func (m *mockM2ApplicationClient) DeleteApplicationFromEnvironment(
	ctx context.Context, params *m2.DeleteApplicationFromEnvironmentInput, _ ...func(*m2.Options),
) (*m2.DeleteApplicationFromEnvironmentOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*m2.DeleteApplicationFromEnvironmentOutput), args.Error(1)
}

func (m *mockM2ApplicationClient) DeleteApplication(
	ctx context.Context, params *m2.DeleteApplicationInput, _ ...func(*m2.Options),
) (*m2.DeleteApplicationOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*m2.DeleteApplicationOutput), args.Error(1)
}

func Test_Mock_M2Application_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockM2ApplicationClient)
	firstPage := mock.MatchedBy(func(in *m2.ListApplicationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *m2.ListApplicationsInput) bool {
		return ptr.ToString(in.NextToken) == "M2Application-page-2"
	})

	page1 := &m2.ListApplicationsOutput{
		Applications: []m2types.ApplicationSummary{{
			ApplicationId:  ptr.String("test-id"),
			Name:           ptr.String("test-name"),
			ApplicationArn: ptr.String("test-arn"),
			Status:         m2types.ApplicationLifecycleRunning,
			EnvironmentId:  ptr.String("test-environment-id"),
			EngineType:     m2types.EngineTypeMicrofocus,
			CreationTime:   ptr.Time(now),
		}},
		NextToken: ptr.String("M2Application-page-2"),
	}
	page2 := &m2.ListApplicationsOutput{
		Applications: []m2types.ApplicationSummary{{
			ApplicationId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListApplications", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListApplications", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := M2ApplicationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*M2Application)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(m2types.ApplicationLifecycleRunning), first.Status)
	a.Equal("test-environment-id", *first.EnvironmentID)
	a.Equal(string(m2types.EngineTypeMicrofocus), first.EngineType)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*M2Application)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_M2Application_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := M2Application{
		ID:            ptr.String("test-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		Status:        string(m2types.ApplicationLifecycleRunning),
		EnvironmentID: ptr.String("test-environment-id"),
		EngineType:    string(m2types.EngineTypeMicrofocus),
		CreatedAt:     ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(m2types.ApplicationLifecycleRunning), props.Get("Status"))
	a.Equal("test-environment-id", props.Get("EnvironmentID"))
	a.Equal(string(m2types.EngineTypeMicrofocus), props.Get("EngineType"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}

func Test_M2Application_Filter(t *testing.T) {
	a := assert.New(t)

	filtered := M2Application{Status: string(m2types.ApplicationLifecycleDeleting)}
	err := filtered.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "already being deleted")

	kept := M2Application{Status: string(m2types.ApplicationLifecycleRunning)}
	a.Nil(kept.Filter())
}

func Test_Mock_M2Application_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockM2ApplicationClient)
	resource := M2Application{svc: mockSvc, ID: ptr.String("app-id"),
		Status: string(m2types.ApplicationLifecycleStopped)}

	mockSvc.On("DeleteApplication", mock.Anything, &m2.DeleteApplicationInput{
		ApplicationId: ptr.String("app-id"),
	}).Return(&m2.DeleteApplicationOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "StopApplication", mock.Anything, mock.Anything)
	mockSvc.AssertNotCalled(t, "DeleteApplicationFromEnvironment", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_M2Application_Remove_RunningInEnvironment(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockM2ApplicationClient)
	resource := M2Application{svc: mockSvc, ID: ptr.String("app-id"), EnvironmentID: ptr.String("env-id"),
		Status: string(m2types.ApplicationLifecycleRunning)}

	mockSvc.On("StopApplication", mock.Anything, &m2.StopApplicationInput{
		ApplicationId: ptr.String("app-id"),
		ForceStop:     true,
	}).Return(&m2.StopApplicationOutput{}, nil).Once()
	mockSvc.On("DeleteApplicationFromEnvironment", mock.Anything, &m2.DeleteApplicationFromEnvironmentInput{
		ApplicationId: ptr.String("app-id"),
		EnvironmentId: ptr.String("env-id"),
	}).Return(&m2.DeleteApplicationFromEnvironmentOutput{}, nil).Once()
	mockSvc.On("DeleteApplication", mock.Anything, &m2.DeleteApplicationInput{
		ApplicationId: ptr.String("app-id"),
	}).Return(nil, errors.New("ConflictException: application is being removed from its environment")).Once()
	mockSvc.On("DeleteApplication", mock.Anything, &m2.DeleteApplicationInput{
		ApplicationId: ptr.String("app-id"),
	}).Return(&m2.DeleteApplicationOutput{}, nil).Once()

	a.NotNil(resource.Remove(context.TODO()))
	a.Equal(string(m2types.ApplicationLifecycleStopping), resource.Status)
	// The retry must not stop the application or remove it from the environment a second time.
	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNumberOfCalls(t, "StopApplication", 1)
	mockSvc.AssertNumberOfCalls(t, "DeleteApplicationFromEnvironment", 1)
	mockSvc.AssertExpectations(t)
}
