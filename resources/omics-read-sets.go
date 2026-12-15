package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/omics"
	omicstypes "github.com/aws/aws-sdk-go-v2/service/omics/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OmicsReadSetResource = "OmicsReadSet"

// OmicsReadSetClient is the subset of the HealthOmics API used by the read set lister and resource.
type OmicsReadSetClient interface {
	ListSequenceStores(ctx context.Context, params *omics.ListSequenceStoresInput,
		optFns ...func(*omics.Options)) (*omics.ListSequenceStoresOutput, error)
	ListReadSets(ctx context.Context, params *omics.ListReadSetsInput,
		optFns ...func(*omics.Options)) (*omics.ListReadSetsOutput, error)
	BatchDeleteReadSet(ctx context.Context, params *omics.BatchDeleteReadSetInput,
		optFns ...func(*omics.Options)) (*omics.BatchDeleteReadSetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsReadSetResource,
		Scope:    nuke.Account,
		Resource: &OmicsReadSet{},
		Lister:   &OmicsReadSetLister{},
	})
}

type OmicsReadSetLister struct {
	mockSvc OmicsReadSetClient
}

// List returns the read sets of every sequence store in the region.
func (l *OmicsReadSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsReadSetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	storePaginator := omics.NewListSequenceStoresPaginator(svc, &omics.ListSequenceStoresInput{
		MaxResults: aws.Int32(100),
	})

	for storePaginator.HasMorePages() {
		storeResp, err := storePaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, store := range storeResp.SequenceStores {
			paginator := omics.NewListReadSetsPaginator(svc, &omics.ListReadSetsInput{
				SequenceStoreId: store.Id,
				MaxResults:      aws.Int32(100),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for i := range resp.ReadSets {
					readSet := &resp.ReadSets[i]
					resources = append(resources, &OmicsReadSet{
						svc:             svc,
						ID:              readSet.Id,
						Name:            readSet.Name,
						SequenceStoreID: store.Id,
						Status:          string(readSet.Status),
						FileType:        string(readSet.FileType),
						SampleID:        readSet.SampleId,
						SubjectID:       readSet.SubjectId,
						CreationTime:    readSet.CreationTime,
					})
				}
			}
		}
	}

	return resources, nil
}

type OmicsReadSet struct {
	svc             OmicsReadSetClient
	ID              *string
	Name            *string
	SequenceStoreID *string
	Status          string
	FileType        string
	SampleID        *string
	SubjectID       *string
	CreationTime    *time.Time
}

func (r *OmicsReadSet) Filter() error {
	if r.Status == string(omicstypes.ReadSetStatusDeleting) || r.Status == string(omicstypes.ReadSetStatusDeleted) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

// Remove deletes the read set. BatchDeleteReadSet reports per read set failures in its response
// rather than as an error, so those are turned into an error here.
func (r *OmicsReadSet) Remove(ctx context.Context) error {
	resp, err := r.svc.BatchDeleteReadSet(ctx, &omics.BatchDeleteReadSetInput{
		Ids:             []string{aws.ToString(r.ID)},
		SequenceStoreId: r.SequenceStoreID,
	})
	if err != nil {
		return err
	}

	if len(resp.Errors) > 0 {
		messages := make([]string, 0, len(resp.Errors))
		for _, e := range resp.Errors {
			messages = append(messages, fmt.Sprintf("%s: %s", aws.ToString(e.Code), aws.ToString(e.Message)))
		}
		return fmt.Errorf("unable to delete read set: %s", strings.Join(messages, "; "))
	}

	return nil
}

func (r *OmicsReadSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsReadSet) String() string {
	return fmt.Sprintf("%s -> %s", aws.ToString(r.SequenceStoreID), aws.ToString(r.ID))
}
