package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/backupgateway"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const BackupGatewayHypervisorResource = "BackupGatewayHypervisor"

// BackupGatewayHypervisorClient is the subset of the Backup Gateway API used by the hypervisor
// lister and resource, so both can be exercised with a mock.
type BackupGatewayHypervisorClient interface {
	ListHypervisors(ctx context.Context, params *backupgateway.ListHypervisorsInput,
		optFns ...func(*backupgateway.Options)) (*backupgateway.ListHypervisorsOutput, error)
	DeleteHypervisor(ctx context.Context, params *backupgateway.DeleteHypervisorInput,
		optFns ...func(*backupgateway.Options)) (*backupgateway.DeleteHypervisorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     BackupGatewayHypervisorResource,
		Scope:    nuke.Account,
		Resource: &BackupGatewayHypervisor{},
		Lister:   &BackupGatewayHypervisorLister{},
		// Gateways are associated with a hypervisor, so they are removed first.
		DependsOn: []string{
			BackupGatewayGatewayResource,
		},
	})
}

type BackupGatewayHypervisorLister struct {
	mockSvc BackupGatewayHypervisorClient
}

func (l *BackupGatewayHypervisorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc BackupGatewayHypervisorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = backupgateway.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := backupgateway.NewListHypervisorsPaginator(svc, &backupgateway.ListHypervisorsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Hypervisors {
			hv := &resp.Hypervisors[i]
			resources = append(resources, &BackupGatewayHypervisor{
				svc:       svc,
				ARN:       hv.HypervisorArn,
				Name:      hv.Name,
				Host:      hv.Host,
				KmsKeyArn: hv.KmsKeyArn,
				State:     string(hv.State),
			})
		}
	}

	return resources, nil
}

type BackupGatewayHypervisor struct {
	svc       BackupGatewayHypervisorClient
	ARN       *string
	Name      *string
	Host      *string
	KmsKeyArn *string
	State     string
}

func (r *BackupGatewayHypervisor) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteHypervisor(ctx, &backupgateway.DeleteHypervisorInput{
		HypervisorArn: r.ARN,
	})
	return err
}

func (r *BackupGatewayHypervisor) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *BackupGatewayHypervisor) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
