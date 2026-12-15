package resources

import (
	"context"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/medicalimaging"
	medicalimagingtypes "github.com/aws/aws-sdk-go-v2/service/medicalimaging/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MedicalImagingImageSetResource = "MedicalImagingImageSet"

// MedicalImagingImageSetClient is the interface for the medicalimaging operations
// that the MedicalImagingImageSet lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MedicalImagingImageSetClient interface {
	ListDatastores(ctx context.Context,
		params *medicalimaging.ListDatastoresInput, optFns ...func(*medicalimaging.Options),
	) (*medicalimaging.ListDatastoresOutput, error)
	SearchImageSets(ctx context.Context,
		params *medicalimaging.SearchImageSetsInput, optFns ...func(*medicalimaging.Options),
	) (*medicalimaging.SearchImageSetsOutput, error)
	DeleteImageSet(ctx context.Context,
		params *medicalimaging.DeleteImageSetInput, optFns ...func(*medicalimaging.Options),
	) (*medicalimaging.DeleteImageSetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MedicalImagingImageSetResource,
		Scope:    nuke.Account,
		Resource: &MedicalImagingImageSet{},
		Lister:   &MedicalImagingImageSetLister{},
	})
}

type MedicalImagingImageSetLister struct {
	mockSvc MedicalImagingImageSetClient
}

// List searches every active data store for its image sets. Image sets must be deleted before
// their data store can be deleted.
func (l *MedicalImagingImageSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MedicalImagingImageSetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = medicalimaging.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	parents := medicalimaging.NewListDatastoresPaginator(svc, &medicalimaging.ListDatastoresInput{
		MaxResults: aws.Int32(50),
	})

	for parents.HasMorePages() {
		parentResp, err := parents.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for p := range parentResp.DatastoreSummaries {
			parent := &parentResp.DatastoreSummaries[p]

			if parent.DatastoreStatus != medicalimagingtypes.DatastoreStatusActive {
				continue
			}

			paginator := medicalimaging.NewSearchImageSetsPaginator(svc, &medicalimaging.SearchImageSetsInput{
				DatastoreId: parent.DatastoreId,
				MaxResults:  aws.Int32(50),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for i := range resp.ImageSetsMetadataSummaries {
					item := &resp.ImageSetsMetadataSummaries[i]
					newResource := &MedicalImagingImageSet{
						svc:         svc,
						ID:          item.ImageSetId,
						DatastoreID: parent.DatastoreId,
						Version:     item.Version,
						IsPrimary:   item.IsPrimary,
						StorageTier: string(item.StorageTier),
						CreatedAt:   item.CreatedAt,
						UpdatedAt:   item.UpdatedAt,
					}

					resources = append(resources, newResource)
				}
			}
		}
	}

	return resources, nil
}

type MedicalImagingImageSet struct {
	svc         MedicalImagingImageSetClient
	ID          *string
	DatastoreID *string
	Version     *int32
	IsPrimary   *bool
	StorageTier string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *MedicalImagingImageSet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteImageSet(ctx, &medicalimaging.DeleteImageSetInput{
		DatastoreId: r.DatastoreID,
		ImageSetId:  r.ID,
	})
	return err
}

func (r *MedicalImagingImageSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MedicalImagingImageSet) String() string {
	return ptr.ToString(r.ID)
}
