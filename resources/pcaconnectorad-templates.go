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

const PCAConnectorADTemplateResource = "PCAConnectorADTemplate"

// PCAConnectorADTemplateClient is the interface for the pcaconnectorad operations
// that the PCAConnectorADTemplate lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PCAConnectorADTemplateClient interface {
	ListConnectors(ctx context.Context,
		params *pcaconnectorad.ListConnectorsInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListConnectorsOutput, error)
	ListTemplates(ctx context.Context,
		params *pcaconnectorad.ListTemplatesInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListTemplatesOutput, error)
	ListTagsForResource(ctx context.Context,
		params *pcaconnectorad.ListTagsForResourceInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListTagsForResourceOutput, error)
	DeleteTemplate(ctx context.Context,
		params *pcaconnectorad.DeleteTemplateInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.DeleteTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PCAConnectorADTemplateResource,
		Scope:    nuke.Account,
		Resource: &PCAConnectorADTemplate{},
		Lister:   &PCAConnectorADTemplateLister{},
	})
}

type PCAConnectorADTemplateLister struct {
	mockSvc PCAConnectorADTemplateClient
}

func (l *PCAConnectorADTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PCAConnectorADTemplateClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = pcaconnectorad.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	parents := pcaconnectorad.NewListConnectorsPaginator(svc, &pcaconnectorad.ListConnectorsInput{
		MaxResults: aws.Int32(100),
	})

	for parents.HasMorePages() {
		parentResp, err := parents.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for p := range parentResp.Connectors {
			parent := &parentResp.Connectors[p]

			if parent.Status == pcaconnectoradtypes.ConnectorStatusDeleting {
				continue
			}

			paginator := pcaconnectorad.NewListTemplatesPaginator(svc, &pcaconnectorad.ListTemplatesInput{
				ConnectorArn: parent.Arn,
				MaxResults:   aws.Int32(100),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for i := range resp.Templates {
					item := &resp.Templates[i]
					newResource := &PCAConnectorADTemplate{
						svc:              svc,
						ARN:              item.Arn,
						Name:             item.Name,
						ConnectorARN:     parent.Arn,
						ObjectIdentifier: item.ObjectIdentifier,
						Status:           string(item.Status),
						CreatedAt:        item.CreatedAt,
						UpdatedAt:        item.UpdatedAt,
					}

					if newResource.ARN != nil {
						tagsResp, err := svc.ListTagsForResource(ctx, &pcaconnectorad.ListTagsForResourceInput{
							ResourceArn: newResource.ARN,
						})
						if err != nil {
							opts.Logger.WithError(err).Warnf("unable to fetch tags for PCAConnectorADTemplate: %s", *newResource.ARN)
						} else {
							newResource.Tags = tagsResp.Tags
						}
					}

					resources = append(resources, newResource)
				}
			}
		}
	}

	return resources, nil
}

type PCAConnectorADTemplate struct {
	svc              PCAConnectorADTemplateClient
	ARN              *string
	Name             *string
	ConnectorARN     *string
	ObjectIdentifier *string
	Status           string
	CreatedAt        *time.Time
	UpdatedAt        *time.Time
	Tags             map[string]string
}

func (r *PCAConnectorADTemplate) Filter() error {
	if r.Status == string(pcaconnectoradtypes.TemplateStatusDeleting) {
		return fmt.Errorf("template is already being deleted")
	}

	return nil
}

func (r *PCAConnectorADTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTemplate(ctx, &pcaconnectorad.DeleteTemplateInput{
		TemplateArn: r.ARN,
	})
	return err
}

func (r *PCAConnectorADTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PCAConnectorADTemplate) String() string {
	return ptr.ToString(r.Name)
}
