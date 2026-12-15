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

type mockDRSSourceServerClient struct {
	mock.Mock
}

func (m *mockDRSSourceServerClient) DescribeSourceServers(ctx context.Context,
	params *drs.DescribeSourceServersInput, _ ...func(*drs.Options),
) (*drs.DescribeSourceServersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DescribeSourceServersOutput), args.Error(1)
}

func (m *mockDRSSourceServerClient) DisconnectSourceServer(ctx context.Context,
	params *drs.DisconnectSourceServerInput, _ ...func(*drs.Options),
) (*drs.DisconnectSourceServerOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DisconnectSourceServerOutput), args.Error(1)
}

func (m *mockDRSSourceServerClient) DeleteSourceServer(ctx context.Context,
	params *drs.DeleteSourceServerInput, _ ...func(*drs.Options),
) (*drs.DeleteSourceServerOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DeleteSourceServerOutput), args.Error(1)
}

func Test_DRSSourceServer_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DRSSourceServer{
		ID:                 ptr.String("dss-id"),
		ARN:                ptr.String("dss-arn"),
		RecoveryInstanceID: ptr.String("dss-recovery-instance-id"),
		SourceNetworkID:    ptr.String("dss-source-network-id"),
		ReplicationState:   "dss-replication-state",
		Tags:               map[string]string{"dss-tag": "dss-tag-value"},
	}

	props := r.Properties()

	a.Equal("dss-id", props.Get("ID"))
	a.Equal("dss-arn", props.Get("ARN"))
	a.Equal("dss-recovery-instance-id", props.Get("RecoveryInstanceID"))
	a.Equal("dss-source-network-id", props.Get("SourceNetworkID"))
	a.Equal("dss-replication-state", props.Get("ReplicationState"))
	a.Equal("dss-tag-value", props.Get("tag:dss-tag"))
}

func Test_DRSSourceServer_String(t *testing.T) {
	a := assert.New(t)

	r := &DRSSourceServer{
		ID: ptr.String("dss-id-string"),
	}

	a.Equal("dss-id-string", r.String())
}

func Test_Mock_DRSSourceServer_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSSourceServerClient)

	r := &DRSSourceServer{
		svc:              mockSvc,
		ID:               ptr.String("id-1"),
		ReplicationState: string(drstypes.DataReplicationStateContinuous),
	}

	mockSvc.On("DisconnectSourceServer", mock.Anything, &drs.DisconnectSourceServerInput{
		SourceServerID: ptr.String("id-1"),
	}).Return(&drs.DisconnectSourceServerOutput{}, nil).Once()

	mockSvc.On("DeleteSourceServer", mock.Anything, &drs.DeleteSourceServerInput{
		SourceServerID: ptr.String("id-1"),
	}).Return(&drs.DeleteSourceServerOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSSourceServer_Remove_AlreadyDisconnected(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSSourceServerClient)

	r := &DRSSourceServer{
		svc:              mockSvc,
		ID:               ptr.String("id-1"),
		ReplicationState: string(drstypes.DataReplicationStateDisconnected),
	}

	mockSvc.On("DeleteSourceServer", mock.Anything, &drs.DeleteSourceServerInput{
		SourceServerID: ptr.String("id-1"),
	}).Return(&drs.DeleteSourceServerOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertNotCalled(t, "DisconnectSourceServer", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSSourceServer_Remove_DeleteFails(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSSourceServerClient)

	r := &DRSSourceServer{
		svc:              mockSvc,
		ID:               ptr.String("id-1"),
		ReplicationState: string(drstypes.DataReplicationStateContinuous),
	}

	mockSvc.On("DisconnectSourceServer", mock.Anything, mock.Anything).Return(
		(*drs.DisconnectSourceServerOutput)(nil), errors.New("disconnect failed")).Once()
	mockSvc.On("DeleteSourceServer", mock.Anything, mock.Anything).Return(
		(*drs.DeleteSourceServerOutput)(nil), errors.New("delete failed")).Once()

	err := r.Remove(context.TODO())
	a.Error(err)
	a.Contains(err.Error(), "disconnect failed")
	a.Contains(err.Error(), "delete failed")
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSSourceServer_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dss-tag"
	tagValue := "dss-tag-value"

	mockSvc := new(mockDRSSourceServerClient)

	firstPage := mock.MatchedBy(func(in *drs.DescribeSourceServersInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *drs.DescribeSourceServersInput) bool {
		return aws.ToString(in.NextToken) == "dss-page-2"
	})

	page1 := &drs.DescribeSourceServersOutput{
		Items: []drstypes.SourceServer{
			{
				SourceServerID:      ptr.String("dss-id-0"),
				Arn:                 ptr.String("dss-arn-0"),
				RecoveryInstanceId:  ptr.String("dss-recovery-instance-id-0"),
				SourceNetworkID:     ptr.String("dss-source-network-id-0"),
				Tags:                map[string]string{tagKey: tagValue},
				DataReplicationInfo: &drstypes.DataReplicationInfo{DataReplicationState: drstypes.DataReplicationStateContinuous},
			},
		},
		NextToken: ptr.String("dss-page-2"),
	}
	mockSvc.On("DescribeSourceServers", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &drs.DescribeSourceServersOutput{
		Items: []drstypes.SourceServer{
			{
				SourceServerID:      ptr.String("dss-id-1"),
				Arn:                 ptr.String("dss-arn-1"),
				RecoveryInstanceId:  ptr.String("dss-recovery-instance-id-1"),
				SourceNetworkID:     ptr.String("dss-source-network-id-1"),
				Tags:                map[string]string{tagKey: tagValue},
				DataReplicationInfo: &drstypes.DataReplicationInfo{DataReplicationState: drstypes.DataReplicationStateContinuous},
			},
		},
	}
	mockSvc.On("DescribeSourceServers", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DRSSourceServerLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DRSSourceServer)
	a.Equal("dss-id-0", aws.ToString(r.ID))
	a.Equal("dss-arn-0", aws.ToString(r.ARN))
	a.Equal("dss-recovery-instance-id-0", aws.ToString(r.RecoveryInstanceID))
	a.Equal("dss-source-network-id-0", aws.ToString(r.SourceNetworkID))
	a.Equal(tagValue, r.Tags[tagKey])
	a.Equal(string(drstypes.DataReplicationStateContinuous), r.ReplicationState)

	r = resources[1].(*DRSSourceServer)
	a.Equal("dss-id-1", aws.ToString(r.ID))
	a.Equal("dss-arn-1", aws.ToString(r.ARN))
	a.Equal("dss-recovery-instance-id-1", aws.ToString(r.RecoveryInstanceID))
	a.Equal("dss-source-network-id-1", aws.ToString(r.SourceNetworkID))
	a.Equal(tagValue, r.Tags[tagKey])
	a.Equal(string(drstypes.DataReplicationStateContinuous), r.ReplicationState)

	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSSourceServer_List_NotInitialized(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSSourceServerClient)

	notInitialized := &drstypes.UninitializedAccountException{Message: ptr.String("not initialized")}
	mockSvc.On("DescribeSourceServers", mock.Anything, mock.Anything).Return(
		(*drs.DescribeSourceServersOutput)(nil), notInitialized).Once()

	lister := DRSSourceServerLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Empty(resources)
	mockSvc.AssertExpectations(t)
}
