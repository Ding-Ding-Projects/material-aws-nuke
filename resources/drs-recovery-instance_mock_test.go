package resources

import (
	"context"
	"errors"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/drs"
	drstypes "github.com/aws/aws-sdk-go-v2/service/drs/types"
)

type mockDRSRecoveryInstanceClient struct {
	mock.Mock
}

func (m *mockDRSRecoveryInstanceClient) DescribeRecoveryInstances(ctx context.Context,
	params *drs.DescribeRecoveryInstancesInput, _ ...func(*drs.Options),
) (*drs.DescribeRecoveryInstancesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DescribeRecoveryInstancesOutput), args.Error(1)
}

func (m *mockDRSRecoveryInstanceClient) DisconnectRecoveryInstance(ctx context.Context,
	params *drs.DisconnectRecoveryInstanceInput, _ ...func(*drs.Options),
) (*drs.DisconnectRecoveryInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DisconnectRecoveryInstanceOutput), args.Error(1)
}

func (m *mockDRSRecoveryInstanceClient) DeleteRecoveryInstance(ctx context.Context,
	params *drs.DeleteRecoveryInstanceInput, _ ...func(*drs.Options),
) (*drs.DeleteRecoveryInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DeleteRecoveryInstanceOutput), args.Error(1)
}

func Test_DRSRecoveryInstance_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DRSRecoveryInstance{
		ID:               ptr.String("dri-id"),
		ARN:              ptr.String("dri-arn"),
		SourceServerID:   ptr.String("dri-source-server-id"),
		EC2InstanceID:    ptr.String("dri-ec2-instance-id"),
		IsDrill:          ptr.Bool(true),
		ReplicationState: "dri-replication-state",
		Tags:             map[string]string{"dri-tag": "dri-tag-value"},
	}

	props := r.Properties()

	a.Equal("dri-id", props.Get("ID"))
	a.Equal("dri-arn", props.Get("ARN"))
	a.Equal("dri-source-server-id", props.Get("SourceServerID"))
	a.Equal("dri-ec2-instance-id", props.Get("EC2InstanceID"))
	a.Equal("true", props.Get("IsDrill"))
	a.Equal("dri-replication-state", props.Get("ReplicationState"))
	a.Equal("dri-tag-value", props.Get("tag:dri-tag"))
}

func Test_DRSRecoveryInstance_String(t *testing.T) {
	a := assert.New(t)

	r := &DRSRecoveryInstance{
		ID: ptr.String("dri-id-string"),
	}

	a.Equal("dri-id-string", r.String())
}

func Test_Mock_DRSRecoveryInstance_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSRecoveryInstanceClient)

	r := &DRSRecoveryInstance{
		svc:              mockSvc,
		ID:               ptr.String("id-1"),
		ReplicationState: string(drstypes.RecoveryInstanceDataReplicationStateContinuous),
	}

	mockSvc.On("DisconnectRecoveryInstance", mock.Anything, &drs.DisconnectRecoveryInstanceInput{
		RecoveryInstanceID: ptr.String("id-1"),
	}).Return(&drs.DisconnectRecoveryInstanceOutput{}, nil).Once()

	mockSvc.On("DeleteRecoveryInstance", mock.Anything, &drs.DeleteRecoveryInstanceInput{
		RecoveryInstanceID: ptr.String("id-1"),
	}).Return(&drs.DeleteRecoveryInstanceOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSRecoveryInstance_Remove_AlreadyDisconnected(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSRecoveryInstanceClient)

	r := &DRSRecoveryInstance{
		svc:              mockSvc,
		ID:               ptr.String("id-1"),
		ReplicationState: string(drstypes.RecoveryInstanceDataReplicationStateDisconnected),
	}

	mockSvc.On("DeleteRecoveryInstance", mock.Anything, &drs.DeleteRecoveryInstanceInput{
		RecoveryInstanceID: ptr.String("id-1"),
	}).Return(&drs.DeleteRecoveryInstanceOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertNotCalled(t, "DisconnectRecoveryInstance", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSRecoveryInstance_Remove_DeleteFails(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSRecoveryInstanceClient)

	r := &DRSRecoveryInstance{
		svc:              mockSvc,
		ID:               ptr.String("id-1"),
		ReplicationState: string(drstypes.RecoveryInstanceDataReplicationStateContinuous),
	}

	mockSvc.On("DisconnectRecoveryInstance", mock.Anything, mock.Anything).Return(
		(*drs.DisconnectRecoveryInstanceOutput)(nil), errors.New("disconnect failed")).Once()
	mockSvc.On("DeleteRecoveryInstance", mock.Anything, mock.Anything).Return(
		(*drs.DeleteRecoveryInstanceOutput)(nil), errors.New("delete failed")).Once()

	err := r.Remove(context.TODO())
	a.Error(err)
	a.Contains(err.Error(), "disconnect failed")
	a.Contains(err.Error(), "delete failed")
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSRecoveryInstance_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dri-tag"
	tagValue := "dri-tag-value"

	mockSvc := new(mockDRSRecoveryInstanceClient)

	firstPage := mock.MatchedBy(func(in *drs.DescribeRecoveryInstancesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *drs.DescribeRecoveryInstancesInput) bool {
		return aws.ToString(in.NextToken) == "dri-page-2"
	})

	page1 := &drs.DescribeRecoveryInstancesOutput{
		Items: []drstypes.RecoveryInstance{
			{
				RecoveryInstanceID: ptr.String("dri-id-0"),
				Arn:                ptr.String("dri-arn-0"),
				SourceServerID:     ptr.String("dri-source-server-id-0"),
				Ec2InstanceID:      ptr.String("dri-ec2-instance-id-0"),
				IsDrill:            ptr.Bool(true),
				Tags:               map[string]string{tagKey: tagValue},
				DataReplicationInfo: &drstypes.RecoveryInstanceDataReplicationInfo{
					DataReplicationState: drstypes.RecoveryInstanceDataReplicationStateContinuous,
				},
			},
		},
		NextToken: ptr.String("dri-page-2"),
	}
	mockSvc.On("DescribeRecoveryInstances", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &drs.DescribeRecoveryInstancesOutput{
		Items: []drstypes.RecoveryInstance{
			{
				RecoveryInstanceID: ptr.String("dri-id-1"),
				Arn:                ptr.String("dri-arn-1"),
				SourceServerID:     ptr.String("dri-source-server-id-1"),
				Ec2InstanceID:      ptr.String("dri-ec2-instance-id-1"),
				IsDrill:            ptr.Bool(true),
				Tags:               map[string]string{tagKey: tagValue},
				DataReplicationInfo: &drstypes.RecoveryInstanceDataReplicationInfo{
					DataReplicationState: drstypes.RecoveryInstanceDataReplicationStateContinuous,
				},
			},
		},
	}
	mockSvc.On("DescribeRecoveryInstances", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DRSRecoveryInstanceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DRSRecoveryInstance)
	a.Equal("dri-id-0", aws.ToString(r.ID))
	a.Equal("dri-arn-0", aws.ToString(r.ARN))
	a.Equal("dri-source-server-id-0", aws.ToString(r.SourceServerID))
	a.Equal("dri-ec2-instance-id-0", aws.ToString(r.EC2InstanceID))
	a.True(*r.IsDrill)
	a.Equal(tagValue, r.Tags[tagKey])
	a.Equal(string(drstypes.RecoveryInstanceDataReplicationStateContinuous), r.ReplicationState)

	r = resources[1].(*DRSRecoveryInstance)
	a.Equal("dri-id-1", aws.ToString(r.ID))
	a.Equal("dri-arn-1", aws.ToString(r.ARN))
	a.Equal("dri-source-server-id-1", aws.ToString(r.SourceServerID))
	a.Equal("dri-ec2-instance-id-1", aws.ToString(r.EC2InstanceID))
	a.True(*r.IsDrill)
	a.Equal(tagValue, r.Tags[tagKey])
	a.Equal(string(drstypes.RecoveryInstanceDataReplicationStateContinuous), r.ReplicationState)

	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSRecoveryInstance_List_NotInitialized(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSRecoveryInstanceClient)

	notInitialized := &drstypes.UninitializedAccountException{Message: ptr.String("not initialized")}
	mockSvc.On("DescribeRecoveryInstances", mock.Anything, mock.Anything).Return(
		(*drs.DescribeRecoveryInstancesOutput)(nil), notInitialized).Once()

	lister := DRSRecoveryInstanceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Empty(resources)
	mockSvc.AssertExpectations(t)
}
