package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/schemas"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SchemasSchemaResource = "SchemasSchema"

// SchemasSchemaClient is the subset of the EventBridge Schemas API used by the schema lister and
// resource.
type SchemasSchemaClient interface {
	ListRegistries(ctx context.Context, params *schemas.ListRegistriesInput,
		optFns ...func(*schemas.Options)) (*schemas.ListRegistriesOutput, error)
	ListSchemas(ctx context.Context, params *schemas.ListSchemasInput,
		optFns ...func(*schemas.Options)) (*schemas.ListSchemasOutput, error)
	DeleteSchema(ctx context.Context, params *schemas.DeleteSchemaInput,
		optFns ...func(*schemas.Options)) (*schemas.DeleteSchemaOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SchemasSchemaResource,
		Scope:    nuke.Account,
		Resource: &SchemasSchema{},
		Lister:   &SchemasSchemaLister{},
	})
}

type SchemasSchemaLister struct {
	mockSvc SchemasSchemaClient
}

// List returns the schemas in every registry except the AWS provided ones, whose schemas cannot be
// deleted and are never listed here.
func (l *SchemasSchemaLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc SchemasSchemaClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = schemas.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	regPaginator := schemas.NewListRegistriesPaginator(svc, &schemas.ListRegistriesInput{
		Limit: aws.Int32(100),
	})

	for regPaginator.HasMorePages() {
		regResp, err := regPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, reg := range regResp.Registries {
			if schemasIsAWSRegistry(reg.RegistryName) {
				continue
			}

			paginator := schemas.NewListSchemasPaginator(svc, &schemas.ListSchemasInput{
				RegistryName: reg.RegistryName,
				Limit:        aws.Int32(100),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for _, schema := range resp.Schemas {
					resources = append(resources, &SchemasSchema{
						svc:          svc,
						Name:         schema.SchemaName,
						RegistryName: reg.RegistryName,
						ARN:          schema.SchemaArn,
						VersionCount: schema.VersionCount,
						LastModified: schema.LastModified,
						Tags:         schema.Tags,
					})
				}
			}
		}
	}

	return resources, nil
}

type SchemasSchema struct {
	svc          SchemasSchemaClient
	Name         *string
	RegistryName *string
	ARN          *string
	VersionCount *int64
	LastModified *time.Time
	Tags         map[string]string
}

func (r *SchemasSchema) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSchema(ctx, &schemas.DeleteSchemaInput{
		RegistryName: r.RegistryName,
		SchemaName:   r.Name,
	})
	return err
}

func (r *SchemasSchema) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SchemasSchema) String() string {
	return fmt.Sprintf("%s -> %s", aws.ToString(r.RegistryName), aws.ToString(r.Name))
}
