package resources

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/supplychain"
	supplychaintypes "github.com/aws/aws-sdk-go-v2/service/supplychain/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SupplyChainInstanceResource = "SupplyChainInstance"

// SupplyChainInstanceClient is the subset of the AWS Supply Chain API used by the instance lister
// and resource.
type SupplyChainInstanceClient interface {
	ListInstances(ctx context.Context, params *supplychain.ListInstancesInput,
		optFns ...func(*supplychain.Options)) (*supplychain.ListInstancesOutput, error)
	DeleteInstance(ctx context.Context, params *supplychain.DeleteInstanceInput,
		optFns ...func(*supplychain.Options)) (*supplychain.DeleteInstanceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SupplyChainInstanceResource,
		Scope:    nuke.Account,
		Resource: &SupplyChainInstance{},
		Lister:   &SupplyChainInstanceLister{},
	})
}

type SupplyChainInstanceLister struct {
	mockSvc SupplyChainInstanceClient
}

// List returns every Supply Chain instance. Data lake namespaces, datasets and integration flows
// live inside an instance and are removed together with it.
func (l *SupplyChainInstanceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc SupplyChainInstanceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = supplychain.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := supplychain.NewListInstancesPaginator(svc, &supplychain.ListInstancesInput{
		MaxResults: aws.Int32(20),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Instances {
			instance := &resp.Instances[i]
			resources = append(resources, &SupplyChainInstance{
				svc:          svc,
				ID:           instance.InstanceId,
				Name:         instance.InstanceName,
				State:        string(instance.State),
				CreatedTime:  instance.CreatedTime,
				WebAppDomain: instance.WebAppDnsDomain,
			})
		}
	}

	return resources, nil
}

type SupplyChainInstance struct {
	svc          SupplyChainInstanceClient
	ID           *string
	Name         *string
	State        string
	CreatedTime  *time.Time
	WebAppDomain *string
}

func (r *SupplyChainInstance) Filter() error {
	switch r.State {
	case string(supplychaintypes.InstanceStateDeleting), string(supplychaintypes.InstanceStateDeleted):
		return errors.New("instance is already deleted or being deleted")
	}
	return nil
}

func (r *SupplyChainInstance) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteInstance(ctx, &supplychain.DeleteInstanceInput{
		InstanceId: r.ID,
	})
	return err
}

func (r *SupplyChainInstance) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SupplyChainInstance) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
