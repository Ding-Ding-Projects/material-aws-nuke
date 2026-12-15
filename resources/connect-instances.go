package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/connect"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ConnectInstanceResource = "ConnectInstance"

// ConnectInstanceClient is the subset of the Amazon Connect API used by the instance lister and
// resource.
type ConnectInstanceClient interface {
	ListInstances(ctx context.Context, params *connect.ListInstancesInput,
		optFns ...func(*connect.Options)) (*connect.ListInstancesOutput, error)
	DeleteInstance(ctx context.Context, params *connect.DeleteInstanceInput,
		optFns ...func(*connect.Options)) (*connect.DeleteInstanceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ConnectInstanceResource,
		Scope:    nuke.Account,
		Resource: &ConnectInstance{},
		Lister:   &ConnectInstanceLister{},
	})
}

type ConnectInstanceLister struct {
	mockSvc ConnectInstanceClient
}

func (l *ConnectInstanceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ConnectInstanceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = connect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := connect.NewListInstancesPaginator(svc, &connect.ListInstancesInput{
		MaxResults: aws.Int32(10),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, instance := range resp.InstanceSummaryList {
			resources = append(resources, &ConnectInstance{
				svc:                    svc,
				ID:                     instance.Id,
				ARN:                    instance.Arn,
				Alias:                  instance.InstanceAlias,
				Status:                 string(instance.InstanceStatus),
				IdentityManagementType: string(instance.IdentityManagementType),
				CreatedTime:            instance.CreatedTime,
			})
		}
	}

	return resources, nil
}

type ConnectInstance struct {
	svc                    ConnectInstanceClient
	ID                     *string
	ARN                    *string
	Alias                  *string
	Status                 string
	IdentityManagementType string
	CreatedTime            *time.Time
}

// Remove deletes the instance. Amazon Connect limits how many instances an account can create or
// delete in a 30-day period, so a delete can be refused until that window has passed.
func (r *ConnectInstance) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteInstance(ctx, &connect.DeleteInstanceInput{
		InstanceId: r.ID,
	})
	return err
}

func (r *ConnectInstance) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ConnectInstance) String() string {
	if r.Alias != nil && *r.Alias != "" {
		return *r.Alias
	}
	return *r.ID
}
