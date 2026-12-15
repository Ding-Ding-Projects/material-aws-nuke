package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/m2"
	m2types "github.com/aws/aws-sdk-go-v2/service/m2/types"
)

type mockM2EnvironmentClient struct {
	mock.Mock
}

func (m *mockM2EnvironmentClient) ListEnvironments(
	ctx context.Context, params *m2.ListEnvironmentsInput, _ ...func(*m2.Options),
) (*m2.ListEnvironmentsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*m2.ListEnvironmentsOutput), args.Error(1)
}

func (m *mockM2EnvironmentClient) DeleteEnvironment(
	ctx context.Context, params *m2.DeleteEnvironmentInput, _ ...func(*m2.Options),
) (*m2.DeleteEnvironmentOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*m2.DeleteEnvironmentOutput), args.Error(1)
}

func Test_Mock_M2Environment_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockM2EnvironmentClient)
	firstPage := mock.MatchedBy(func(in *m2.ListEnvironmentsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *m2.ListEnvironmentsInput) bool {
		return ptr.ToString(in.NextToken) == "M2Environment-page-2"
	})

	page1 := &m2.ListEnvironmentsOutput{
		Environments: []m2types.EnvironmentSummary{{
			EnvironmentId:  ptr.String("test-id"),
			Name:           ptr.String("test-name"),
			EnvironmentArn: ptr.String("test-arn"),
			Status:         m2types.EnvironmentLifecycleAvailable,
			EngineType:     m2types.EngineTypeMicrofocus,
			EngineVersion:  ptr.String("8.0.0"),
			InstanceType:   ptr.String("M2.m5.large"),
			CreationTime:   ptr.Time(now),
		}},
		NextToken: ptr.String("M2Environment-page-2"),
	}
	page2 := &m2.ListEnvironmentsOutput{
		Environments: []m2types.EnvironmentSummary{{
			EnvironmentId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListEnvironments", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListEnvironments", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := M2EnvironmentLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*M2Environment)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(m2types.EnvironmentLifecycleAvailable), first.Status)
	a.Equal(string(m2types.EngineTypeMicrofocus), first.EngineType)
	a.Equal("8.0.0", *first.EngineVersion)
	a.Equal("M2.m5.large", *first.InstanceType)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*M2Environment)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_M2Environment_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockM2EnvironmentClient)
	resource := M2Environment{
		svc:           mockSvc,
		ID:            ptr.String("test-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		Status:        string(m2types.EnvironmentLifecycleAvailable),
		EngineType:    string(m2types.EngineTypeMicrofocus),
		EngineVersion: ptr.String("8.0.0"),
		InstanceType:  ptr.String("M2.m5.large"),
		CreatedAt:     ptr.Time(now),
	}

	mockSvc.On("DeleteEnvironment", mock.Anything, &m2.DeleteEnvironmentInput{
		EnvironmentId: resource.ID,
	}).Return(&m2.DeleteEnvironmentOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_M2Environment_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := M2Environment{
		ID:            ptr.String("test-id"),
		Name:          ptr.String("test-name"),
		ARN:           ptr.String("test-arn"),
		Status:        string(m2types.EnvironmentLifecycleAvailable),
		EngineType:    string(m2types.EngineTypeMicrofocus),
		EngineVersion: ptr.String("8.0.0"),
		InstanceType:  ptr.String("M2.m5.large"),
		CreatedAt:     ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(m2types.EnvironmentLifecycleAvailable), props.Get("Status"))
	a.Equal(string(m2types.EngineTypeMicrofocus), props.Get("EngineType"))
	a.Equal("8.0.0", props.Get("EngineVersion"))
	a.Equal("M2.m5.large", props.Get("InstanceType"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}

func Test_M2Environment_Filter(t *testing.T) {
	a := assert.New(t)

	filtered := M2Environment{Status: string(m2types.EnvironmentLifecycleDeleting)}
	err := filtered.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "already being deleted")

	kept := M2Environment{Status: string(m2types.EnvironmentLifecycleAvailable)}
	a.Nil(kept.Filter())
}
