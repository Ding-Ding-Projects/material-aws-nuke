package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/omics"
	omicstypes "github.com/aws/aws-sdk-go-v2/service/omics/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OmicsVariantStoreResource = "OmicsVariantStore"

// OmicsVariantStoreClient is the subset of the HealthOmics API used by the variant store lister and resource.
type OmicsVariantStoreClient interface {
	ListVariantStores(ctx context.Context, params *omics.ListVariantStoresInput,
		optFns ...func(*omics.Options)) (*omics.ListVariantStoresOutput, error)
	DeleteVariantStore(ctx context.Context, params *omics.DeleteVariantStoreInput,
		optFns ...func(*omics.Options)) (*omics.DeleteVariantStoreOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsVariantStoreResource,
		Scope:    nuke.Account,
		Resource: &OmicsVariantStore{},
		Lister:   &OmicsVariantStoreLister{},
	})
}

type OmicsVariantStoreLister struct {
	mockSvc OmicsVariantStoreClient
}

func (l *OmicsVariantStoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsVariantStoreClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListVariantStoresPaginator(svc, &omics.ListVariantStoresInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, store := range resp.VariantStores {
			resources = append(resources, &OmicsVariantStore{
				svc:            svc,
				ID:             store.Id,
				Name:           store.Name,
				ARN:            store.StoreArn,
				Status:         string(store.Status),
				StoreSizeBytes: store.StoreSizeBytes,
				CreationTime:   store.CreationTime,
			})
		}
	}

	return resources, nil
}

type OmicsVariantStore struct {
	svc            OmicsVariantStoreClient
	ID             *string
	Name           *string
	ARN            *string
	Status         string
	StoreSizeBytes *int64
	CreationTime   *time.Time
}

func (r *OmicsVariantStore) Filter() error {
	if r.Status == string(omicstypes.StoreStatusDeleting) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

// Remove deletes the variant store with Force set, so a store that still holds data is
// deleted together with that data.
func (r *OmicsVariantStore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVariantStore(ctx, &omics.DeleteVariantStoreInput{
		Name:  r.Name,
		Force: true,
	})
	return err
}

func (r *OmicsVariantStore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsVariantStore) String() string {
	return *r.Name
}
