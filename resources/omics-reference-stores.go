package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/omics"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OmicsReferenceStoreResource = "OmicsReferenceStore"

// OmicsReferenceStoreClient is the subset of the HealthOmics API used by the reference store lister and resource.
type OmicsReferenceStoreClient interface {
	ListReferenceStores(ctx context.Context, params *omics.ListReferenceStoresInput,
		optFns ...func(*omics.Options)) (*omics.ListReferenceStoresOutput, error)
	DeleteReferenceStore(ctx context.Context, params *omics.DeleteReferenceStoreInput,
		optFns ...func(*omics.Options)) (*omics.DeleteReferenceStoreOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsReferenceStoreResource,
		Scope:    nuke.Account,
		Resource: &OmicsReferenceStore{},
		Lister:   &OmicsReferenceStoreLister{},
		// A reference store can only be deleted once it holds no reference genomes.
		DependsOn: []string{
			OmicsReferenceResource,
		},
	})
}

type OmicsReferenceStoreLister struct {
	mockSvc OmicsReferenceStoreClient
}

func (l *OmicsReferenceStoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsReferenceStoreClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListReferenceStoresPaginator(svc, &omics.ListReferenceStoresInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, store := range resp.ReferenceStores {
			resources = append(resources, &OmicsReferenceStore{
				svc:          svc,
				ID:           store.Id,
				Name:         store.Name,
				ARN:          store.Arn,
				CreationTime: store.CreationTime,
			})
		}
	}

	return resources, nil
}

type OmicsReferenceStore struct {
	svc          OmicsReferenceStoreClient
	ID           *string
	Name         *string
	ARN          *string
	CreationTime *time.Time
}

func (r *OmicsReferenceStore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteReferenceStore(ctx, &omics.DeleteReferenceStoreInput{
		Id: r.ID,
	})
	return err
}

func (r *OmicsReferenceStore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsReferenceStore) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
