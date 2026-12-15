package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/braket"
	brakettypes "github.com/aws/aws-sdk-go-v2/service/braket/types"
)

type mockBraketJobClient struct {
	mock.Mock
}

func (m *mockBraketJobClient) SearchJobs(ctx context.Context, params *braket.SearchJobsInput,
	_ ...func(*braket.Options)) (*braket.SearchJobsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*braket.SearchJobsOutput), args.Error(1)
}

func (m *mockBraketJobClient) CancelJob(ctx context.Context, params *braket.CancelJobInput,
	_ ...func(*braket.Options)) (*braket.CancelJobOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*braket.CancelJobOutput), args.Error(1)
}

func Test_Mock_BraketJob_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBraketJobClient)
	tags := map[string]string{"QuantumProject": "qc-research"}

	mockSvc.On("SearchJobs", mock.Anything, mock.MatchedBy(func(in *braket.SearchJobsInput) bool {
		return in.Filters != nil && in.NextToken == nil
	})).Return(&braket.SearchJobsOutput{
		Jobs: []brakettypes.JobSummary{
			{JobArn: ptr.String("arn:aws:braket:us-east-1:123456789012:job/job-1"), JobName: ptr.String("job-1"),
				Status: brakettypes.JobPrimaryStatusRunning, Tags: tags},
			{JobArn: ptr.String("arn:aws:braket:us-east-1:123456789012:job/old"), JobName: ptr.String("old"),
				Status: brakettypes.JobPrimaryStatusCompleted},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("SearchJobs", mock.Anything, mock.MatchedBy(func(in *braket.SearchJobsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&braket.SearchJobsOutput{
		Jobs: []brakettypes.JobSummary{
			{JobArn: ptr.String("arn:aws:braket:us-east-1:123456789012:job/job-2"), JobName: ptr.String("job-2"),
				Status: brakettypes.JobPrimaryStatusQueued},
			{JobArn: ptr.String("arn:aws:braket:us-east-1:123456789012:job/gone"), JobName: ptr.String("gone"),
				Status: brakettypes.JobPrimaryStatusCancelled},
		},
	}, nil).Once()

	lister := BraketJobLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	// Completed and canceled jobs are skipped because they can neither be canceled nor deleted.
	a.Len(resources, 2)
	a.Equal("job-1", resources[0].(*BraketJob).String())
	a.Equal(tags, resources[0].(*BraketJob).Tags)
	a.Equal("job-2", resources[1].(*BraketJob).String())
	a.Equal(string(brakettypes.JobPrimaryStatusQueued), resources[1].(*BraketJob).Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_BraketJob_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBraketJobClient)

	arn := "arn:aws:braket:us-east-1:123456789012:job/job-1"
	mockSvc.On("CancelJob", mock.Anything, &braket.CancelJobInput{
		JobArn: ptr.String(arn),
	}).Return(&braket.CancelJobOutput{}, nil)

	r := BraketJob{svc: mockSvc, ARN: ptr.String(arn), Name: ptr.String("job-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_BraketJob_Filter(t *testing.T) {
	a := assert.New(t)

	for _, status := range []brakettypes.JobPrimaryStatus{
		brakettypes.JobPrimaryStatusQueued, brakettypes.JobPrimaryStatusRunning,
	} {
		r := BraketJob{Name: ptr.String("job"), Status: string(status)}
		a.Nil(r.Filter(), string(status))
	}

	for _, status := range []brakettypes.JobPrimaryStatus{
		brakettypes.JobPrimaryStatusCancelling, brakettypes.JobPrimaryStatusCancelled,
		brakettypes.JobPrimaryStatusCompleted, brakettypes.JobPrimaryStatusFailed,
	} {
		r := BraketJob{Name: ptr.String("job"), Status: string(status)}
		a.NotNil(r.Filter(), string(status))
	}
}

func Test_BraketJob_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := BraketJob{
		ARN:       ptr.String("arn:aws:braket:us-east-1:123456789012:job/job-1"),
		Name:      ptr.String("job-1"),
		Device:    ptr.String("arn:aws:braket:::device/quantum-simulator/amazon/sv1"),
		Status:    "RUNNING",
		CreatedAt: &now,
		Tags:      map[string]string{"QuantumProject": "qc-research"},
	}

	props := r.Properties()
	a.Equal("arn:aws:braket:us-east-1:123456789012:job/job-1", props.Get("ARN"))
	a.Equal("job-1", props.Get("Name"))
	a.Equal("arn:aws:braket:::device/quantum-simulator/amazon/sv1", props.Get("Device"))
	a.Equal("RUNNING", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("qc-research", props.Get("tag:QuantumProject"))
	a.Equal("job-1", r.String())
}
