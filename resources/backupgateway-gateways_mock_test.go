package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/backupgateway"
	backupgatewaytypes "github.com/aws/aws-sdk-go-v2/service/backupgateway/types"
)

type mockBackupGatewayGatewayClient struct {
	mock.Mock
}

func (m *mockBackupGatewayGatewayClient) ListGateways(ctx context.Context, params *backupgateway.ListGatewaysInput,
	_ ...func(*backupgateway.Options)) (*backupgateway.ListGatewaysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*backupgateway.ListGatewaysOutput), args.Error(1)
}

func (m *mockBackupGatewayGatewayClient) DeleteGateway(ctx context.Context, params *backupgateway.DeleteGatewayInput,
	_ ...func(*backupgateway.Options)) (*backupgateway.DeleteGatewayOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*backupgateway.DeleteGatewayOutput), args.Error(1)
}

func Test_Mock_BackupGatewayGateway_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBackupGatewayGatewayClient)

	mockSvc.On("ListGateways", mock.Anything, mock.MatchedBy(func(in *backupgateway.ListGatewaysInput) bool {
		return in.NextToken == nil
	})).Return(&backupgateway.ListGatewaysOutput{
		Gateways: []backupgatewaytypes.Gateway{
			{GatewayArn: ptr.String("arn:aws:backup-gateway:us-east-1:123456789012:gateway/bgw-1"),
				GatewayDisplayName: ptr.String("vmware-gw"), GatewayType: backupgatewaytypes.GatewayTypeBackupVm,
				HypervisorId: ptr.String("hype-1")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListGateways", mock.Anything, mock.MatchedBy(func(in *backupgateway.ListGatewaysInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&backupgateway.ListGatewaysOutput{
		Gateways: []backupgatewaytypes.Gateway{
			{GatewayArn: ptr.String("arn:aws:backup-gateway:us-east-1:123456789012:gateway/bgw-2")},
		},
	}, nil).Once()

	lister := BackupGatewayGatewayLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*BackupGatewayGateway)
	a.Equal("vmware-gw", first.String())
	a.Equal("BACKUP_VM", first.Type)
	a.Equal("hype-1", *first.HypervisorID)
	a.Equal("arn:aws:backup-gateway:us-east-1:123456789012:gateway/bgw-2", resources[1].(*BackupGatewayGateway).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_BackupGatewayGateway_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBackupGatewayGatewayClient)

	arn := "arn:aws:backup-gateway:us-east-1:123456789012:gateway/bgw-1"
	mockSvc.On("DeleteGateway", mock.Anything, &backupgateway.DeleteGatewayInput{
		GatewayArn: ptr.String(arn),
	}).Return(&backupgateway.DeleteGatewayOutput{}, nil)

	r := BackupGatewayGateway{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_BackupGatewayGateway_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := BackupGatewayGateway{
		ARN:          ptr.String("arn:aws:backup-gateway:us-east-1:123456789012:gateway/bgw-1"),
		Name:         ptr.String("vmware-gw"),
		Type:         "BACKUP_VM",
		HypervisorID: ptr.String("hype-1"),
		LastSeenTime: &now,
	}

	props := r.Properties()
	a.Equal("arn:aws:backup-gateway:us-east-1:123456789012:gateway/bgw-1", props.Get("ARN"))
	a.Equal("vmware-gw", props.Get("Name"))
	a.Equal("BACKUP_VM", props.Get("Type"))
	a.Equal("hype-1", props.Get("HypervisorID"))
	a.Equal(now.Format(time.RFC3339), props.Get("LastSeenTime"))
	a.Equal("vmware-gw", r.String())
}
