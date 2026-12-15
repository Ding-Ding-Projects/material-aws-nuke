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

const PCAConnectorADConnectorResource = "PCAConnectorADConnector"

// PCAConnectorADConnectorClient is the interface for the pcaconnectorad operations
// that the PCAConnectorADConnector lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PCAConnectorADConnectorClient interface {
	ListConnectors(ctx context.Context,
		params *pcaconnectorad.ListConnectorsInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListConnectorsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *pcaconnectorad.ListTagsForResourceInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListTagsForResourceOutput, error)
	DeleteConnector(ctx context.Context,
		params *pcaconnectorad.DeleteConnectorInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.DeleteConnectorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PCAConnectorADConnectorResource,
		Scope:    nuke.Account,
		Resource: &PCAConnectorADConnector{},
		Lister:   &PCAConnectorADConnectorLister{},
	})
}

type PCAConnectorADConnectorLister struct {
	mockSvc PCAConnectorADConnectorClient
}

func (l *PCAConnectorADConnectorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PCAConnectorADConnectorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = pcaconnectorad.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := pcaconnectorad.NewListConnectorsPaginator(svc, &pcaconnectorad.ListConnectorsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Connectors {
			item := &resp.Connectors[i]
			newResource := &PCAConnectorADConnector{
				svc:                     svc,
				ARN:                     item.Arn,
				DirectoryID:             item.DirectoryId,
				CertificateAuthorityARN: item.CertificateAuthorityArn,
				Status:                  string(item.Status),
				CreatedAt:               item.CreatedAt,
				UpdatedAt:               item.UpdatedAt,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &pcaconnectorad.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PCAConnectorADConnector: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PCAConnectorADConnector struct {
	svc                     PCAConnectorADConnectorClient
	ARN                     *string
	DirectoryID             *string
	CertificateAuthorityARN *string
	Status                  string
	CreatedAt               *time.Time
	UpdatedAt               *time.Time
	Tags                    map[string]string
}

func (r *PCAConnectorADConnector) Filter() error {
	if r.Status == string(pcaconnectoradtypes.ConnectorStatusDeleting) {
		return fmt.Errorf("connector is already being deleted")
	}

	return nil
}

func (r *PCAConnectorADConnector) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConnector(ctx, &pcaconnectorad.DeleteConnectorInput{
		ConnectorArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PCAConnectorADConnector) DependsOn() []string {
	return []string{
		PCAConnectorADTemplateResource,
	}
}

func (r *PCAConnectorADConnector) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PCAConnectorADConnector) String() string {
	return ptr.ToString(r.ARN)
}
