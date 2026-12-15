package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mwaa"
	mwaatypes "github.com/aws/aws-sdk-go-v2/service/mwaa/types"
)

type mockMWAAEnvironmentClient struct {
	mock.Mock
}

func (m *mockMWAAEnvironmentClient) ListEnvironments(ctx context.Context, params *mwaa.ListEnvironmentsInput,
	_ ...func(*mwaa.Options)) (*mwaa.ListEnvironmentsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mwaa.ListEnvironmentsOutput), args.Error(1)
}

func (m *mockMWAAEnvironmentClient) GetEnvironment(ctx context.Context, params *mwaa.GetEnvironmentInput,
	_ ...func(*mwaa.Options)) (*mwaa.GetEnvironmentOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mwaa.GetEnvironmentOutput), args.Error(1)
}

func (m *mockMWAAEnvironmentClient) DeleteEnvironment(ctx context.Context, params *mwaa.DeleteEnvironmentInput,
	_ ...func(*mwaa.Options)) (*mwaa.DeleteEnvironmentOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mwaa.DeleteEnvironmentOutput), args.Error(1)
}

func Test_Mock_MWAAEnvironment_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMWAAEnvironmentClient)

	mockSvc.On("ListEnvironments", mock.Anything, mock.MatchedBy(func(in *mwaa.ListEnvironmentsInput) bool {
		return in.NextToken == nil
	})).Return(&mwaa.ListEnvironmentsOutput{
		Environments: []string{"env-1"},
		NextToken:    ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListEnvironments", mock.Anything, mock.MatchedBy(func(in *mwaa.ListEnvironmentsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&mwaa.ListEnvironmentsOutput{
		Environments: []string{"env-2"},
	}, nil).Once()

	for _, name := range []string{"env-1", "env-2"} {
		mockSvc.On("GetEnvironment", mock.Anything, &mwaa.GetEnvironmentInput{Name: ptr.String(name)}).
			Return(&mwaa.GetEnvironmentOutput{
				Environment: &mwaatypes.Environment{
					Name:   ptr.String(name),
					Arn:    ptr.String("arn:aws:airflow:us-east-2:012345678901:environment/" + name),
					Status: mwaatypes.EnvironmentStatusAvailable,
					Tags:   map[string]string{"Environment": "test"},
				},
			}, nil).Once()
	}

	lister := MWAAEnvironmentLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	env := resources[1].(*MWAAEnvironment)
	a.Equal("env-2", *env.Name)
	a.Equal("AVAILABLE", env.Status)
	a.Equal("test", env.Tags["Environment"])
	mockSvc.AssertExpectations(t)
}

func Test_Mock_MWAAEnvironment_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMWAAEnvironmentClient)

	mockSvc.On("DeleteEnvironment", mock.Anything, &mwaa.DeleteEnvironmentInput{
		Name: ptr.String("env-1"),
	}).Return(&mwaa.DeleteEnvironmentOutput{}, nil).Once()

	r := MWAAEnvironment{svc: mockSvc, Name: ptr.String("env-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_MWAAEnvironment_Properties(t *testing.T) {
	a := assert.New(t)
	createdAt := time.Now()

	r := MWAAEnvironment{
		Name:             ptr.String("env-1"),
		ARN:              ptr.String("arn:aws:airflow:us-east-2:012345678901:environment/env-1"),
		Status:           "AVAILABLE",
		AirflowVersion:   ptr.String("2.10.3"),
		EnvironmentClass: ptr.String("mw1.small"),
		CreatedAt:        &createdAt,
		Tags:             map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("env-1", props.Get("Name"))
	a.Equal("AVAILABLE", props.Get("Status"))
	a.Equal("2.10.3", props.Get("AirflowVersion"))
	a.Equal("mw1.small", props.Get("EnvironmentClass"))
	a.Equal(createdAt.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("env-1", r.String())
}

func Test_MWAAEnvironment_Filter(t *testing.T) {
	a := assert.New(t)

	r := MWAAEnvironment{Name: ptr.String("env-1"), Status: string(mwaatypes.EnvironmentStatusDeleting)}
	a.NotNil(r.Filter())

	r.Status = string(mwaatypes.EnvironmentStatusAvailable)
	a.Nil(r.Filter())
}
