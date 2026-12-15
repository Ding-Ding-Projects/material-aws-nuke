package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/schemas"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SchemasDiscovererResource = "SchemasDiscoverer"

// SchemasDiscovererClient is the subset of the EventBridge Schemas API used by the discoverer lister
// and resource.
type SchemasDiscovererClient interface {
	ListDiscoverers(ctx context.Context, params *schemas.ListDiscoverersInput,
		optFns ...func(*schemas.Options)) (*schemas.ListDiscoverersOutput, error)
	DeleteDiscoverer(ctx context.Context, params *schemas.DeleteDiscovererInput,
		optFns ...func(*schemas.Options)) (*schemas.DeleteDiscovererOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SchemasDiscovererResource,
		Scope:    nuke.Account,
		Resource: &SchemasDiscoverer{},
		Lister:   &SchemasDiscovererLister{},
	})
}

type SchemasDiscovererLister struct {
	mockSvc SchemasDiscovererClient
}

func (l *SchemasDiscovererLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc SchemasDiscovererClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = schemas.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := schemas.NewListDiscoverersPaginator(svc, &schemas.ListDiscoverersInput{
		Limit: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, d := range resp.Discoverers {
			resources = append(resources, &SchemasDiscoverer{
				svc:          svc,
				ID:           d.DiscovererId,
				ARN:          d.DiscovererArn,
				SourceARN:    d.SourceArn,
				State:        string(d.State),
				CrossAccount: d.CrossAccount,
				Tags:         d.Tags,
			})
		}
	}

	return resources, nil
}

type SchemasDiscoverer struct {
	svc          SchemasDiscovererClient
	ID           *string
	ARN          *string
	SourceARN    *string
	State        string
	CrossAccount *bool
	Tags         map[string]string
}

func (r *SchemasDiscoverer) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDiscoverer(ctx, &schemas.DeleteDiscovererInput{
		DiscovererId: r.ID,
	})
	return err
}

func (r *SchemasDiscoverer) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SchemasDiscoverer) String() string {
	return *r.ID
}
