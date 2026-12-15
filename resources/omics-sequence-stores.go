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

const OmicsSequenceStoreResource = "OmicsSequenceStore"

// OmicsSequenceStoreClient is the subset of the HealthOmics API used by the sequence store lister and resource.
type OmicsSequenceStoreClient interface {
	ListSequenceStores(ctx context.Context, params *omics.ListSequenceStoresInput,
		optFns ...func(*omics.Options)) (*omics.ListSequenceStoresOutput, error)
	DeleteSequenceStore(ctx context.Context, params *omics.DeleteSequenceStoreInput,
		optFns ...func(*omics.Options)) (*omics.DeleteSequenceStoreOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsSequenceStoreResource,
		Scope:    nuke.Account,
		Resource: &OmicsSequenceStore{},
		Lister:   &OmicsSequenceStoreLister{},
		// A sequence store can only be deleted once it holds no read sets.
		DependsOn: []string{
			OmicsReadSetResource,
		},
	})
}

type OmicsSequenceStoreLister struct {
	mockSvc OmicsSequenceStoreClient
}

func (l *OmicsSequenceStoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsSequenceStoreClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListSequenceStoresPaginator(svc, &omics.ListSequenceStoresInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, store := range resp.SequenceStores {
			resources = append(resources, &OmicsSequenceStore{
				svc:          svc,
				ID:           store.Id,
				Name:         store.Name,
				ARN:          store.Arn,
				Status:       string(store.Status),
				CreationTime: store.CreationTime,
			})
		}
	}

	return resources, nil
}

type OmicsSequenceStore struct {
	svc          OmicsSequenceStoreClient
	ID           *string
	Name         *string
	ARN          *string
	Status       string
	CreationTime *time.Time
}

func (r *OmicsSequenceStore) Filter() error {
	if r.Status == string(omicstypes.SequenceStoreStatusDeleting) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *OmicsSequenceStore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSequenceStore(ctx, &omics.DeleteSequenceStoreInput{
		Id: r.ID,
	})
	return err
}

func (r *OmicsSequenceStore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsSequenceStore) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
