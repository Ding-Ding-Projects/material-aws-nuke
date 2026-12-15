package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pcaconnectorscep"
	pcaconnectorsceptypes "github.com/aws/aws-sdk-go-v2/service/pcaconnectorscep/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PCAConnectorSCEPConnectorResource = "PCAConnectorSCEPConnector"

// PCAConnectorSCEPConnectorClient is the interface for the pcaconnectorscep operations
// that the PCAConnectorSCEPConnector lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PCAConnectorSCEPConnectorClient interface {
	ListConnectors(ctx context.Context,
		params *pcaconnectorscep.ListConnectorsInput, optFns ...func(*pcaconnectorscep.Options),
	) (*pcaconnectorscep.ListConnectorsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *pcaconnectorscep.ListTagsForResourceInput, optFns ...func(*pcaconnectorscep.Options),
	) (*pcaconnectorscep.ListTagsForResourceOutput, error)
	DeleteConnector(ctx context.Context,
		params *pcaconnectorscep.DeleteConnectorInput, optFns ...func(*pcaconnectorscep.Options),
	) (*pcaconnectorscep.DeleteConnectorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PCAConnectorSCEPConnectorResource,
		Scope:    nuke.Account,
		Resource: &PCAConnectorSCEPConnector{},
		Lister:   &PCAConnectorSCEPConnectorLister{},
	})
}

type PCAConnectorSCEPConnectorLister struct {
	mockSvc PCAConnectorSCEPConnectorClient
}

// List returns the SCEP connectors. Deleting a connector also deletes its challenges, so
// challenges are not handled as a separate resource.
func (l *PCAConnectorSCEPConnectorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PCAConnectorSCEPConnectorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = pcaconnectorscep.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := pcaconnectorscep.NewListConnectorsPaginator(svc, &pcaconnectorscep.ListConnectorsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Connectors {
			item := &resp.Connectors[i]
			newResource := &PCAConnectorSCEPConnector{
				svc:                     svc,
				ARN:                     item.Arn,
				Type:                    string(item.Type),
				CertificateAuthorityARN: item.CertificateAuthorityArn,
				Endpoint:                item.Endpoint,
				Status:                  string(item.Status),
				CreatedAt:               item.CreatedAt,
				UpdatedAt:               item.UpdatedAt,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &pcaconnectorscep.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PCAConnectorSCEPConnector: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PCAConnectorSCEPConnector struct {
	svc                     PCAConnectorSCEPConnectorClient
	ARN                     *string
	Type                    string
	CertificateAuthorityARN *string
	Endpoint                *string
	Status                  string
	CreatedAt               *time.Time
	UpdatedAt               *time.Time
	Tags                    map[string]string
}

func (r *PCAConnectorSCEPConnector) Filter() error {
	if r.Status == string(pcaconnectorsceptypes.ConnectorStatusDeleting) {
		return fmt.Errorf("connector is already being deleted")
	}

	return nil
}

func (r *PCAConnectorSCEPConnector) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConnector(ctx, &pcaconnectorscep.DeleteConnectorInput{
		ConnectorArn: r.ARN,
	})
	return err
}

func (r *PCAConnectorSCEPConnector) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PCAConnectorSCEPConnector) String() string {
	return ptr.ToString(r.ARN)
}
