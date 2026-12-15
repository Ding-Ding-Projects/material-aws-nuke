package resources

import (
	"context"
	"errors"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/securitylake"
	securitylaketypes "github.com/aws/aws-sdk-go-v2/service/securitylake/types"
)

type mockSecurityLakeClient struct {
	mock.Mock
}

func (m *mockSecurityLakeClient) ListDataLakes(ctx context.Context, params *securitylake.ListDataLakesInput,
	_ ...func(*securitylake.Options)) (*securitylake.ListDataLakesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*securitylake.ListDataLakesOutput), args.Error(1)
}

func (m *mockSecurityLakeClient) DeleteDataLake(ctx context.Context, params *securitylake.DeleteDataLakeInput,
	_ ...func(*securitylake.Options)) (*securitylake.DeleteDataLakeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*securitylake.DeleteDataLakeOutput), args.Error(1)
}

func (m *mockSecurityLakeClient) ListSubscribers(ctx context.Context, params *securitylake.ListSubscribersInput,
	_ ...func(*securitylake.Options)) (*securitylake.ListSubscribersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*securitylake.ListSubscribersOutput), args.Error(1)
}

func (m *mockSecurityLakeClient) DeleteSubscriber(ctx context.Context, params *securitylake.DeleteSubscriberInput,
	_ ...func(*securitylake.Options)) (*securitylake.DeleteSubscriberOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*securitylake.DeleteSubscriberOutput), args.Error(1)
}

func (m *mockSecurityLakeClient) ListLogSources(ctx context.Context, params *securitylake.ListLogSourcesInput,
	_ ...func(*securitylake.Options)) (*securitylake.ListLogSourcesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*securitylake.ListLogSourcesOutput), args.Error(1)
}

func (m *mockSecurityLakeClient) DeleteCustomLogSource(ctx context.Context, params *securitylake.DeleteCustomLogSourceInput,
	_ ...func(*securitylake.Options)) (*securitylake.DeleteCustomLogSourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*securitylake.DeleteCustomLogSourceOutput), args.Error(1)
}

func Test_Mock_SecurityLakeDataLake_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("ListDataLakes", mock.Anything, &securitylake.ListDataLakesInput{
		Regions: []string{"us-east-2"},
	}).Return(&securitylake.ListDataLakesOutput{
		DataLakes: []securitylaketypes.DataLakeResource{
			{DataLakeArn: ptr.String("arn:aws:securitylake:us-east-2:012345678901:data-lake/default"),
				Region: ptr.String("us-east-2"), CreateStatus: securitylaketypes.DataLakeStatusCompleted},
		},
	}, nil)

	lister := SecurityLakeDataLakeLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 1)

	lake := resources[0].(*SecurityLakeDataLake)
	a.Equal("us-east-2", *lake.Region)
	a.Equal("arn:aws:securitylake:us-east-2:012345678901:data-lake/default", lake.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SecurityLakeDataLake_List_NotEnabled(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("ListDataLakes", mock.Anything, mock.Anything).
		Return((*securitylake.ListDataLakesOutput)(nil), &securitylaketypes.ResourceNotFoundException{})

	lister := SecurityLakeDataLakeLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 0)
}

func Test_Mock_SecurityLakeDataLake_List_Error(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("ListDataLakes", mock.Anything, mock.Anything).
		Return((*securitylake.ListDataLakesOutput)(nil), errors.New("boom"))

	lister := SecurityLakeDataLakeLister{mockSvc: mockSvc}
	_, err := lister.List(context.TODO(), testListerOpts)
	a.NotNil(err)
}

func Test_Mock_SecurityLakeDataLake_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("DeleteDataLake", mock.Anything, &securitylake.DeleteDataLakeInput{
		Regions: []string{"us-east-2"},
	}).Return(&securitylake.DeleteDataLakeOutput{}, nil)

	r := SecurityLakeDataLake{svc: mockSvc, Region: ptr.String("us-east-2")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SecurityLakeDataLake_Properties(t *testing.T) {
	a := assert.New(t)

	r := SecurityLakeDataLake{
		ARN:          ptr.String("arn:lake"),
		Region:       ptr.String("us-east-2"),
		CreateStatus: "COMPLETED",
		S3BucketARN:  ptr.String("arn:aws:s3:::aws-security-data-lake-us-east-2-abc"),
	}

	props := r.Properties()
	a.Equal("arn:lake", props.Get("ARN"))
	a.Equal("us-east-2", props.Get("Region"))
	a.Equal("COMPLETED", props.Get("CreateStatus"))
	a.Equal("arn:aws:s3:::aws-security-data-lake-us-east-2-abc", props.Get("S3BucketARN"))
	a.Equal("arn:lake", r.String())
	a.Equal("us-east-2", (&SecurityLakeDataLake{Region: ptr.String("us-east-2")}).String())
}
