package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/synthetics"
	synthetictypes "github.com/aws/aws-sdk-go-v2/service/synthetics/types"
)

type mockSyntheticsClient struct {
	mock.Mock
}

func (m *mockSyntheticsClient) DescribeCanaries(ctx context.Context, params *synthetics.DescribeCanariesInput,
	_ ...func(*synthetics.Options)) (*synthetics.DescribeCanariesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*synthetics.DescribeCanariesOutput), args.Error(1)
}

func (m *mockSyntheticsClient) StopCanary(ctx context.Context, params *synthetics.StopCanaryInput,
	_ ...func(*synthetics.Options)) (*synthetics.StopCanaryOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*synthetics.StopCanaryOutput), args.Error(1)
}

func (m *mockSyntheticsClient) DeleteCanary(ctx context.Context, params *synthetics.DeleteCanaryInput,
	_ ...func(*synthetics.Options)) (*synthetics.DeleteCanaryOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*synthetics.DeleteCanaryOutput), args.Error(1)
}

func (m *mockSyntheticsClient) ListGroups(ctx context.Context, params *synthetics.ListGroupsInput,
	_ ...func(*synthetics.Options)) (*synthetics.ListGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*synthetics.ListGroupsOutput), args.Error(1)
}

func (m *mockSyntheticsClient) DeleteGroup(ctx context.Context, params *synthetics.DeleteGroupInput,
	_ ...func(*synthetics.Options)) (*synthetics.DeleteGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*synthetics.DeleteGroupOutput), args.Error(1)
}

func Test_Mock_SyntheticsCanary_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSyntheticsClient)
	created := time.Now()

	mockSvc.On("DescribeCanaries", mock.Anything, mock.MatchedBy(func(in *synthetics.DescribeCanariesInput) bool {
		return in.NextToken == nil
	})).Return(&synthetics.DescribeCanariesOutput{
		Canaries: []synthetictypes.Canary{{
			Id:       ptr.String("id-1"),
			Name:     ptr.String("canary-1"),
			Status:   &synthetictypes.CanaryStatus{State: synthetictypes.CanaryStateRunning},
			Timeline: &synthetictypes.CanaryTimeline{Created: &created},
			Tags:     map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("DescribeCanaries", mock.Anything, mock.MatchedBy(func(in *synthetics.DescribeCanariesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&synthetics.DescribeCanariesOutput{
		Canaries: []synthetictypes.Canary{{
			Id:     ptr.String("id-2"),
			Name:   ptr.String("canary-2"),
			Status: &synthetictypes.CanaryStatus{State: synthetictypes.CanaryStateStopped},
		}},
	}, nil).Once()

	lister := SyntheticsCanaryLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*SyntheticsCanary)
	a.Equal("canary-1", *first.Name)
	a.Equal("RUNNING", first.State)
	a.Equal(&created, first.CreatedAt)
	a.Equal("test", first.Tags["Environment"])
	a.Equal("STOPPED", resources[1].(*SyntheticsCanary).State)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SyntheticsCanary_Remove_Stopped(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSyntheticsClient)

	mockSvc.On("DeleteCanary", mock.Anything, &synthetics.DeleteCanaryInput{
		Name:         ptr.String("canary-1"),
		DeleteLambda: true,
	}).Return(&synthetics.DeleteCanaryOutput{}, nil).Once()

	r := SyntheticsCanary{svc: mockSvc, Name: ptr.String("canary-1"), State: "STOPPED"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "StopCanary", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SyntheticsCanary_Remove_Running(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSyntheticsClient)

	mockSvc.On("StopCanary", mock.Anything, &synthetics.StopCanaryInput{
		Name: ptr.String("canary-1"),
	}).Return(&synthetics.StopCanaryOutput{}, nil).Once()
	mockSvc.On("DeleteCanary", mock.Anything, &synthetics.DeleteCanaryInput{
		Name:         ptr.String("canary-1"),
		DeleteLambda: true,
	}).Return(&synthetics.DeleteCanaryOutput{}, nil).Once()

	r := SyntheticsCanary{svc: mockSvc, Name: ptr.String("canary-1"), State: "RUNNING"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_SyntheticsCanary_Properties(t *testing.T) {
	a := assert.New(t)

	r := SyntheticsCanary{
		ID:             ptr.String("id-1"),
		Name:           ptr.String("canary-1"),
		State:          "READY",
		RuntimeVersion: ptr.String("syn-nodejs-puppeteer-9.1"),
		Tags:           map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("canary-1", props.Get("Name"))
	a.Equal("READY", props.Get("State"))
	a.Equal("syn-nodejs-puppeteer-9.1", props.Get("RuntimeVersion"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("canary-1", r.String())
}

func Test_SyntheticsCanary_Filter(t *testing.T) {
	a := assert.New(t)

	r := SyntheticsCanary{Name: ptr.String("canary-1"), State: "DELETING"}
	a.NotNil(r.Filter())

	r.State = "READY"
	a.Nil(r.Filter())
}
