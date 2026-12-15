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

const OmicsAnnotationStoreResource = "OmicsAnnotationStore"

// OmicsAnnotationStoreClient is the subset of the HealthOmics API used by the annotation store lister and resource.
type OmicsAnnotationStoreClient interface {
	ListAnnotationStores(ctx context.Context, params *omics.ListAnnotationStoresInput,
		optFns ...func(*omics.Options)) (*omics.ListAnnotationStoresOutput, error)
	DeleteAnnotationStore(ctx context.Context, params *omics.DeleteAnnotationStoreInput,
		optFns ...func(*omics.Options)) (*omics.DeleteAnnotationStoreOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsAnnotationStoreResource,
		Scope:    nuke.Account,
		Resource: &OmicsAnnotationStore{},
		Lister:   &OmicsAnnotationStoreLister{},
	})
}

type OmicsAnnotationStoreLister struct {
	mockSvc OmicsAnnotationStoreClient
}

func (l *OmicsAnnotationStoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsAnnotationStoreClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListAnnotationStoresPaginator(svc, &omics.ListAnnotationStoresInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AnnotationStores {
			store := &resp.AnnotationStores[i]
			resources = append(resources, &OmicsAnnotationStore{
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

type OmicsAnnotationStore struct {
	svc            OmicsAnnotationStoreClient
	ID             *string
	Name           *string
	ARN            *string
	Status         string
	StoreSizeBytes *int64
	CreationTime   *time.Time
}

func (r *OmicsAnnotationStore) Filter() error {
	if r.Status == string(omicstypes.StoreStatusDeleting) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

// Remove deletes the annotation store with Force set, so a store that still holds data is
// deleted together with that data.
func (r *OmicsAnnotationStore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAnnotationStore(ctx, &omics.DeleteAnnotationStoreInput{
		Name:  r.Name,
		Force: true,
	})
	return err
}

func (r *OmicsAnnotationStore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsAnnotationStore) String() string {
	return *r.Name
}
