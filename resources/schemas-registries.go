package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/schemas"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SchemasRegistryResource = "SchemasRegistry"

// SchemasRegistryClient is the subset of the EventBridge Schemas API used by the registry lister and
// resource.
type SchemasRegistryClient interface {
	ListRegistries(ctx context.Context, params *schemas.ListRegistriesInput,
		optFns ...func(*schemas.Options)) (*schemas.ListRegistriesOutput, error)
	DeleteRegistry(ctx context.Context, params *schemas.DeleteRegistryInput,
		optFns ...func(*schemas.Options)) (*schemas.DeleteRegistryOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SchemasRegistryResource,
		Scope:    nuke.Account,
		Resource: &SchemasRegistry{},
		Lister:   &SchemasRegistryLister{},
		// Remove the schemas in a registry first, and the discoverers that would otherwise keep
		// writing new schemas into the discovered-schemas registry.
		DependsOn: []string{
			SchemasSchemaResource,
			SchemasDiscovererResource,
		},
	})
}

type SchemasRegistryLister struct {
	mockSvc SchemasRegistryClient
}

func (l *SchemasRegistryLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc SchemasRegistryClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = schemas.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := schemas.NewListRegistriesPaginator(svc, &schemas.ListRegistriesInput{
		Limit: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, reg := range resp.Registries {
			resources = append(resources, &SchemasRegistry{
				svc:  svc,
				Name: reg.RegistryName,
				ARN:  reg.RegistryArn,
				Tags: reg.Tags,
			})
		}
	}

	return resources, nil
}

type SchemasRegistry struct {
	svc  SchemasRegistryClient
	Name *string
	ARN  *string
	Tags map[string]string
}

// Filter skips the registries that AWS provides, such as aws.events.
func (r *SchemasRegistry) Filter() error {
	if schemasIsAWSRegistry(r.Name) {
		return fmt.Errorf("cannot delete AWS provided registry")
	}
	return nil
}

func (r *SchemasRegistry) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRegistry(ctx, &schemas.DeleteRegistryInput{
		RegistryName: r.Name,
	})
	return err
}

func (r *SchemasRegistry) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SchemasRegistry) String() string {
	return *r.Name
}

// schemasIsAWSRegistry reports whether a registry is provided by AWS. AWS provided registry names
// start with "aws.", for example aws.events.
func schemasIsAWSRegistry(name *string) bool {
	return strings.HasPrefix(aws.ToString(name), "aws.")
}
