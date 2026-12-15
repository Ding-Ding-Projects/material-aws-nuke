package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/backupgateway"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const BackupGatewayGatewayResource = "BackupGatewayGateway"

// BackupGatewayGatewayClient is the subset of the Backup Gateway API used by the gateway lister
// and resource, so both can be exercised with a mock.
type BackupGatewayGatewayClient interface {
	ListGateways(ctx context.Context, params *backupgateway.ListGatewaysInput,
		optFns ...func(*backupgateway.Options)) (*backupgateway.ListGatewaysOutput, error)
	DeleteGateway(ctx context.Context, params *backupgateway.DeleteGatewayInput,
		optFns ...func(*backupgateway.Options)) (*backupgateway.DeleteGatewayOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     BackupGatewayGatewayResource,
		Scope:    nuke.Account,
		Resource: &BackupGatewayGateway{},
		Lister:   &BackupGatewayGatewayLister{},
	})
}

type BackupGatewayGatewayLister struct {
	mockSvc BackupGatewayGatewayClient
}

func (l *BackupGatewayGatewayLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc BackupGatewayGatewayClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = backupgateway.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := backupgateway.NewListGatewaysPaginator(svc, &backupgateway.ListGatewaysInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Gateways {
			gw := &resp.Gateways[i]
			resources = append(resources, &BackupGatewayGateway{
				svc:          svc,
				ARN:          gw.GatewayArn,
				Name:         gw.GatewayDisplayName,
				Type:         string(gw.GatewayType),
				HypervisorID: gw.HypervisorId,
				LastSeenTime: gw.LastSeenTime,
			})
		}
	}

	return resources, nil
}

type BackupGatewayGateway struct {
	svc          BackupGatewayGatewayClient
	ARN          *string
	Name         *string
	Type         string
	HypervisorID *string
	LastSeenTime *time.Time
}

func (r *BackupGatewayGateway) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteGateway(ctx, &backupgateway.DeleteGatewayInput{
		GatewayArn: r.ARN,
	})
	return err
}

func (r *BackupGatewayGateway) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *BackupGatewayGateway) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
