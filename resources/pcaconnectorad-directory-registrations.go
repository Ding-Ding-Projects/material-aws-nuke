package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pcaconnectorad"
	pcaconnectoradtypes "github.com/aws/aws-sdk-go-v2/service/pcaconnectorad/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PCAConnectorADDirectoryRegistrationResource = "PCAConnectorADDirectoryRegistration"

// PCAConnectorADDirectoryRegistrationClient is the interface for the pcaconnectorad operations
// that the PCAConnectorADDirectoryRegistration lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PCAConnectorADDirectoryRegistrationClient interface {
	ListDirectoryRegistrations(ctx context.Context,
		params *pcaconnectorad.ListDirectoryRegistrationsInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListDirectoryRegistrationsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *pcaconnectorad.ListTagsForResourceInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListTagsForResourceOutput, error)
	DeleteDirectoryRegistration(ctx context.Context,
		params *pcaconnectorad.DeleteDirectoryRegistrationInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.DeleteDirectoryRegistrationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PCAConnectorADDirectoryRegistrationResource,
		Scope:    nuke.Account,
		Resource: &PCAConnectorADDirectoryRegistration{},
		Lister:   &PCAConnectorADDirectoryRegistrationLister{},
	})
}

type PCAConnectorADDirectoryRegistrationLister struct {
	mockSvc PCAConnectorADDirectoryRegistrationClient
}

func (l *PCAConnectorADDirectoryRegistrationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PCAConnectorADDirectoryRegistrationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = pcaconnectorad.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := pcaconnectorad.NewListDirectoryRegistrationsPaginator(svc, &pcaconnectorad.ListDirectoryRegistrationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DirectoryRegistrations {
			item := &resp.DirectoryRegistrations[i]
			newResource := &PCAConnectorADDirectoryRegistration{
				svc:         svc,
				ARN:         item.Arn,
				DirectoryID: item.DirectoryId,
				Status:      string(item.Status),
				CreatedAt:   item.CreatedAt,
				UpdatedAt:   item.UpdatedAt,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &pcaconnectorad.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PCAConnectorADDirectoryRegistration: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PCAConnectorADDirectoryRegistration struct {
	svc         PCAConnectorADDirectoryRegistrationClient
	ARN         *string
	DirectoryID *string
	Status      string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
	Tags        map[string]string
}

func (r *PCAConnectorADDirectoryRegistration) Filter() error {
	if r.Status == string(pcaconnectoradtypes.DirectoryRegistrationStatusDeleting) {
		return fmt.Errorf("directory registration is already being deleted")
	}

	return nil
}

func (r *PCAConnectorADDirectoryRegistration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDirectoryRegistration(ctx, &pcaconnectorad.DeleteDirectoryRegistrationInput{
		DirectoryRegistrationArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PCAConnectorADDirectoryRegistration) DependsOn() []string {
	return []string{
		PCAConnectorADConnectorResource,
		PCAConnectorADServicePrincipalNameResource,
	}
}

func (r *PCAConnectorADDirectoryRegistration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PCAConnectorADDirectoryRegistration) String() string {
	return ptr.ToString(r.DirectoryID)
}
