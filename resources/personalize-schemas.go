package resources

import (
	"context"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/personalize"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PersonalizeSchemaResource = "PersonalizeSchema"

// PersonalizeSchemaClient is the interface for the personalize operations
// that the PersonalizeSchema lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeSchemaClient interface {
	ListSchemas(ctx context.Context,
		params *personalize.ListSchemasInput, optFns ...func(*personalize.Options),
	) (*personalize.ListSchemasOutput, error)
	DeleteSchema(ctx context.Context,
		params *personalize.DeleteSchemaInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteSchemaOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeSchemaResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeSchema{},
		Lister:   &PersonalizeSchemaLister{},
	})
}

type PersonalizeSchemaLister struct {
	mockSvc PersonalizeSchemaClient
}

func (l *PersonalizeSchemaLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeSchemaClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListSchemasPaginator(svc, &personalize.ListSchemasInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Schemas {
			item := &resp.Schemas[i]
			newResource := &PersonalizeSchema{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.SchemaArn,
				Domain:        string(item.Domain),
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PersonalizeSchema struct {
	svc           PersonalizeSchemaClient
	Name          *string
	ARN           *string
	Domain        string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
}

func (r *PersonalizeSchema) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSchema(ctx, &personalize.DeleteSchemaInput{
		SchemaArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PersonalizeSchema) DependsOn() []string {
	return []string{
		PersonalizeDatasetResource,
	}
}

func (r *PersonalizeSchema) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeSchema) String() string {
	return ptr.ToString(r.Name)
}
