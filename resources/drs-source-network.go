package resources

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/drs"
	drstypes "github.com/aws/aws-sdk-go-v2/service/drs/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DRSSourceNetworkResource = "DRSSourceNetwork"

// DRSSourceNetworkClient is the interface for the drs operations used by the Elastic Disaster Recovery source
// network lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DRSSourceNetworkClient interface {
	DescribeSourceNetworks(ctx context.Context, params *drs.DescribeSourceNetworksInput,
		optFns ...func(*drs.Options)) (*drs.DescribeSourceNetworksOutput, error)
	DeleteSourceNetwork(ctx context.Context, params *drs.DeleteSourceNetworkInput,
		optFns ...func(*drs.Options)) (*drs.DeleteSourceNetworkOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DRSSourceNetworkResource,
		Scope:    nuke.Account,
		Resource: &DRSSourceNetwork{},
		Lister:   &DRSSourceNetworkLister{},
		DependsOn: []string{
			DRSSourceServerResource,
		},
	})
}

type DRSSourceNetworkLister struct {
	mockSvc DRSSourceNetworkClient
}

func (l *DRSSourceNetworkLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DRSSourceNetworkClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = drs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &drs.DescribeSourceNetworksInput{}
	paginator := drs.NewDescribeSourceNetworksPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			var ignored *drstypes.UninitializedAccountException
			if errors.As(err, &ignored) {
				return resources, nil
			}
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &DRSSourceNetwork{
				svc:          svc,
				ID:           item.SourceNetworkID,
				ARN:          item.Arn,
				SourceVpcID:  item.SourceVpcID,
				SourceRegion: item.SourceRegion,
				Tags:         item.Tags,
			})
		}
	}

	return resources, nil
}

// DRSSourceNetwork represents an Elastic Disaster Recovery source network.
type DRSSourceNetwork struct {
	svc          DRSSourceNetworkClient
	ID           *string
	ARN          *string
	SourceVpcID  *string
	SourceRegion *string
	Tags         map[string]string
}

func (r *DRSSourceNetwork) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSourceNetwork(ctx, &drs.DeleteSourceNetworkInput{
		SourceNetworkID: r.ID,
	})
	return err
}

func (r *DRSSourceNetwork) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DRSSourceNetwork) String() string {
	return aws.ToString(r.ID)
}
