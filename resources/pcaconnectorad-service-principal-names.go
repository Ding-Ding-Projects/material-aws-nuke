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

const PCAConnectorADServicePrincipalNameResource = "PCAConnectorADServicePrincipalName"

// PCAConnectorADServicePrincipalNameClient is the interface for the pcaconnectorad operations
// that the PCAConnectorADServicePrincipalName lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PCAConnectorADServicePrincipalNameClient interface {
	ListDirectoryRegistrations(ctx context.Context,
		params *pcaconnectorad.ListDirectoryRegistrationsInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListDirectoryRegistrationsOutput, error)
	ListServicePrincipalNames(ctx context.Context,
		params *pcaconnectorad.ListServicePrincipalNamesInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.ListServicePrincipalNamesOutput, error)
	DeleteServicePrincipalName(ctx context.Context,
		params *pcaconnectorad.DeleteServicePrincipalNameInput, optFns ...func(*pcaconnectorad.Options),
	) (*pcaconnectorad.DeleteServicePrincipalNameOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PCAConnectorADServicePrincipalNameResource,
		Scope:    nuke.Account,
		Resource: &PCAConnectorADServicePrincipalName{},
		Lister:   &PCAConnectorADServicePrincipalNameLister{},
	})
}

type PCAConnectorADServicePrincipalNameLister struct {
	mockSvc PCAConnectorADServicePrincipalNameClient
}

func (l *PCAConnectorADServicePrincipalNameLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PCAConnectorADServicePrincipalNameClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = pcaconnectorad.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	parents := pcaconnectorad.NewListDirectoryRegistrationsPaginator(svc, &pcaconnectorad.ListDirectoryRegistrationsInput{
		MaxResults: aws.Int32(100),
	})

	for parents.HasMorePages() {
		parentResp, err := parents.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for p := range parentResp.DirectoryRegistrations {
			parent := &parentResp.DirectoryRegistrations[p]

			if parent.Status == pcaconnectoradtypes.DirectoryRegistrationStatusDeleting {
				continue
			}

			paginator := pcaconnectorad.NewListServicePrincipalNamesPaginator(svc, &pcaconnectorad.ListServicePrincipalNamesInput{
				DirectoryRegistrationArn: parent.Arn,
				MaxResults:               aws.Int32(100),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for i := range resp.ServicePrincipalNames {
					item := &resp.ServicePrincipalNames[i]
					newResource := &PCAConnectorADServicePrincipalName{
						svc:                      svc,
						ConnectorARN:             item.ConnectorArn,
						DirectoryRegistrationARN: parent.Arn,
						Status:                   string(item.Status),
						CreatedAt:                item.CreatedAt,
						UpdatedAt:                item.UpdatedAt,
					}

					resources = append(resources, newResource)
				}
			}
		}
	}

	return resources, nil
}

type PCAConnectorADServicePrincipalName struct {
	svc                      PCAConnectorADServicePrincipalNameClient
	ConnectorARN             *string
	DirectoryRegistrationARN *string
	Status                   string
	CreatedAt                *time.Time
	UpdatedAt                *time.Time
}

func (r *PCAConnectorADServicePrincipalName) Filter() error {
	if r.Status == string(pcaconnectoradtypes.ServicePrincipalNameStatusDeleting) {
		return fmt.Errorf("service principal name is already being deleted")
	}

	return nil
}

func (r *PCAConnectorADServicePrincipalName) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteServicePrincipalName(ctx, &pcaconnectorad.DeleteServicePrincipalNameInput{
		ConnectorArn:             r.ConnectorARN,
		DirectoryRegistrationArn: r.DirectoryRegistrationARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PCAConnectorADServicePrincipalName) DependsOn() []string {
	return []string{
		PCAConnectorADConnectorResource,
	}
}

func (r *PCAConnectorADServicePrincipalName) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PCAConnectorADServicePrincipalName) String() string {
	return ptr.ToString(r.ConnectorARN)
}
