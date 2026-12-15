package resources

import (
	"context"
	"fmt"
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

const MedicalImagingDatastoreResource = "MedicalImagingDatastore"

// MedicalImagingDatastoreClient is the interface for the medicalimaging operations
// that the MedicalImagingDatastore lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MedicalImagingDatastoreClient interface {
	ListDatastores(ctx context.Context,
		params *medicalimaging.ListDatastoresInput, optFns ...func(*medicalimaging.Options),
	) (*medicalimaging.ListDatastoresOutput, error)
	ListTagsForResource(ctx context.Context,
		params *medicalimaging.ListTagsForResourceInput, optFns ...func(*medicalimaging.Options),
	) (*medicalimaging.ListTagsForResourceOutput, error)
	DeleteDatastore(ctx context.Context,
		params *medicalimaging.DeleteDatastoreInput, optFns ...func(*medicalimaging.Options),
	) (*medicalimaging.DeleteDatastoreOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MedicalImagingDatastoreResource,
		Scope:    nuke.Account,
		Resource: &MedicalImagingDatastore{},
		Lister:   &MedicalImagingDatastoreLister{},
	})
}

type MedicalImagingDatastoreLister struct {
	mockSvc MedicalImagingDatastoreClient
}

func (l *MedicalImagingDatastoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MedicalImagingDatastoreClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = medicalimaging.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := medicalimaging.NewListDatastoresPaginator(svc, &medicalimaging.ListDatastoresInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DatastoreSummaries {
			item := &resp.DatastoreSummaries[i]
			newResource := &MedicalImagingDatastore{
				svc:       svc,
				ID:        item.DatastoreId,
				Name:      item.DatastoreName,
				ARN:       item.DatastoreArn,
				Status:    string(item.DatastoreStatus),
				CreatedAt: item.CreatedAt,
				UpdatedAt: item.UpdatedAt,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &medicalimaging.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MedicalImagingDatastore: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MedicalImagingDatastore struct {
	svc       MedicalImagingDatastoreClient
	ID        *string
	Name      *string
	ARN       *string
	Status    string
	CreatedAt *time.Time
	UpdatedAt *time.Time
	Tags      map[string]string
}

func (r *MedicalImagingDatastore) Filter() error {
	if r.Status == string(medicalimagingtypes.DatastoreStatusDeleting) ||
		r.Status == string(medicalimagingtypes.DatastoreStatusDeleted) {
		return fmt.Errorf("data store is already being deleted")
	}

	return nil
}

func (r *MedicalImagingDatastore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDatastore(ctx, &medicalimaging.DeleteDatastoreInput{
		DatastoreId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MedicalImagingDatastore) DependsOn() []string {
	return []string{
		MedicalImagingImageSetResource,
	}
}

func (r *MedicalImagingDatastore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MedicalImagingDatastore) String() string {
	return ptr.ToString(r.Name)
}
