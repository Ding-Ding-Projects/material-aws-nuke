package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/b2bi"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const B2BiTransformerResource = "B2BiTransformer"

// B2BiTransformerClient is the subset of the B2B Data Interchange API used by the transformer lister and resource,
// so both can be exercised with a mock.
type B2BiTransformerClient interface {
	ListTransformers(ctx context.Context, params *b2bi.ListTransformersInput,
		optFns ...func(*b2bi.Options)) (*b2bi.ListTransformersOutput, error)
	DeleteTransformer(ctx context.Context, params *b2bi.DeleteTransformerInput,
		optFns ...func(*b2bi.Options)) (*b2bi.DeleteTransformerOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     B2BiTransformerResource,
		Scope:    nuke.Account,
		Resource: &B2BiTransformer{},
		Lister:   &B2BiTransformerLister{},
		// A transformer cannot be deleted while a capability still references it.
		DependsOn: []string{
			B2BiCapabilityResource,
		},
	})
}

type B2BiTransformerLister struct {
	mockSvc B2BiTransformerClient
}

func (l *B2BiTransformerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc B2BiTransformerClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = b2bi.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := b2bi.NewListTransformersPaginator(svc, &b2bi.ListTransformersInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Transformers {
			item := &resp.Transformers[i]
			resources = append(resources, &B2BiTransformer{
				svc:       svc,
				ID:        item.TransformerId,
				Name:      item.Name,
				Status:    string(item.Status),
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type B2BiTransformer struct {
	svc       B2BiTransformerClient
	ID        *string
	Name      *string
	Status    string
	CreatedAt *time.Time
}

func (r *B2BiTransformer) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTransformer(ctx, &b2bi.DeleteTransformerInput{
		TransformerId: r.ID,
	})
	return err
}

func (r *B2BiTransformer) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *B2BiTransformer) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
