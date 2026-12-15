package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/backupgateway"
	backupgatewaytypes "github.com/aws/aws-sdk-go-v2/service/backupgateway/types"
)

type mockBackupGatewayHypervisorClient struct {
	mock.Mock
}

func (m *mockBackupGatewayHypervisorClient) ListHypervisors(ctx context.Context, params *backupgateway.ListHypervisorsInput,
	_ ...func(*backupgateway.Options)) (*backupgateway.ListHypervisorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*backupgateway.ListHypervisorsOutput), args.Error(1)
}

func (m *mockBackupGatewayHypervisorClient) DeleteHypervisor(ctx context.Context, params *backupgateway.DeleteHypervisorInput,
	_ ...func(*backupgateway.Options)) (*backupgateway.DeleteHypervisorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*backupgateway.DeleteHypervisorOutput), args.Error(1)
}

func Test_Mock_BackupGatewayHypervisor_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBackupGatewayHypervisorClient)

	mockSvc.On("ListHypervisors", mock.Anything, mock.MatchedBy(func(in *backupgateway.ListHypervisorsInput) bool {
		return in.NextToken == nil
	})).Return(&backupgateway.ListHypervisorsOutput{
		Hypervisors: []backupgatewaytypes.Hypervisor{
			{HypervisorArn: ptr.String("arn:aws:backup-gateway:us-east-1:123456789012:hypervisor/hype-1"),
				Name: ptr.String("vcenter"), Host: ptr.String("vcenter.example.internal"),
				State: backupgatewaytypes.HypervisorStateOnline},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListHypervisors", mock.Anything, mock.MatchedBy(func(in *backupgateway.ListHypervisorsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&backupgateway.ListHypervisorsOutput{
		Hypervisors: []backupgatewaytypes.Hypervisor{
			{HypervisorArn: ptr.String("arn:aws:backup-gateway:us-east-1:123456789012:hypervisor/hype-2")},
		},
	}, nil).Once()

	lister := BackupGatewayHypervisorLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*BackupGatewayHypervisor)
	a.Equal("vcenter", first.String())
	a.Equal("ONLINE", first.State)
	a.Equal("arn:aws:backup-gateway:us-east-1:123456789012:hypervisor/hype-2", resources[1].(*BackupGatewayHypervisor).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_BackupGatewayHypervisor_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockBackupGatewayHypervisorClient)

	arn := "arn:aws:backup-gateway:us-east-1:123456789012:hypervisor/hype-1"
	mockSvc.On("DeleteHypervisor", mock.Anything, &backupgateway.DeleteHypervisorInput{
		HypervisorArn: ptr.String(arn),
	}).Return(&backupgateway.DeleteHypervisorOutput{}, nil)

	r := BackupGatewayHypervisor{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_BackupGatewayHypervisor_Properties(t *testing.T) {
	a := assert.New(t)

	r := BackupGatewayHypervisor{
		ARN:   ptr.String("arn:aws:backup-gateway:us-east-1:123456789012:hypervisor/hype-1"),
		Name:  ptr.String("vcenter"),
		Host:  ptr.String("vcenter.example.internal"),
		State: "ONLINE",
	}

	props := r.Properties()
	a.Equal("arn:aws:backup-gateway:us-east-1:123456789012:hypervisor/hype-1", props.Get("ARN"))
	a.Equal("vcenter", props.Get("Name"))
	a.Equal("vcenter.example.internal", props.Get("Host"))
	a.Equal("ONLINE", props.Get("State"))
	a.Equal("vcenter", r.String())
}
