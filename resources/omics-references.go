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

const OmicsReferenceResource = "OmicsReference"

// OmicsReferenceClient is the subset of the HealthOmics API used by the reference genome lister and resource.
type OmicsReferenceClient interface {
	ListReferenceStores(ctx context.Context, params *omics.ListReferenceStoresInput,
		optFns ...func(*omics.Options)) (*omics.ListReferenceStoresOutput, error)
	ListReferences(ctx context.Context, params *omics.ListReferencesInput,
		optFns ...func(*omics.Options)) (*omics.ListReferencesOutput, error)
	DeleteReference(ctx context.Context, params *omics.DeleteReferenceInput,
		optFns ...func(*omics.Options)) (*omics.DeleteReferenceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsReferenceResource,
		Scope:    nuke.Account,
		Resource: &OmicsReference{},
		Lister:   &OmicsReferenceLister{},
	})
}

type OmicsReferenceLister struct {
	mockSvc OmicsReferenceClient
}

// List returns the reference genomes of every reference store in the region.
func (l *OmicsReferenceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsReferenceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	storePaginator := omics.NewListReferenceStoresPaginator(svc, &omics.ListReferenceStoresInput{
		MaxResults: aws.Int32(100),
	})

	for storePaginator.HasMorePages() {
		storeResp, err := storePaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, store := range storeResp.ReferenceStores {
			paginator := omics.NewListReferencesPaginator(svc, &omics.ListReferencesInput{
				ReferenceStoreId: store.Id,
				MaxResults:       aws.Int32(100),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for _, ref := range resp.References {
					resources = append(resources, &OmicsReference{
						svc:              svc,
						ID:               ref.Id,
						Name:             ref.Name,
						ReferenceStoreID: store.Id,
						Status:           string(ref.Status),
						CreationTime:     ref.CreationTime,
					})
				}
			}
		}
	}

	return resources, nil
}

type OmicsReference struct {
	svc              OmicsReferenceClient
	ID               *string
	Name             *string
	ReferenceStoreID *string
	Status           string
	CreationTime     *time.Time
}

func (r *OmicsReference) Filter() error {
	if r.Status == string(omicstypes.ReferenceStatusDeleting) || r.Status == string(omicstypes.ReferenceStatusDeleted) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *OmicsReference) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteReference(ctx, &omics.DeleteReferenceInput{
		Id:               r.ID,
		ReferenceStoreId: r.ReferenceStoreID,
	})
	return err
}

func (r *OmicsReference) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsReference) String() string {
	return fmt.Sprintf("%s -> %s", aws.ToString(r.ReferenceStoreID), aws.ToString(r.ID))
}
