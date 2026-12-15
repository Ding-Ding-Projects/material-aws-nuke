package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/timestreamwrite"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const TimestreamWriteDatabaseResource = "TimestreamWriteDatabase"

// TimestreamWriteDatabaseClient is the subset of the Timestream Write API used by the database
// lister and resource.
type TimestreamWriteDatabaseClient interface {
	ListDatabases(ctx context.Context, params *timestreamwrite.ListDatabasesInput,
		optFns ...func(*timestreamwrite.Options)) (*timestreamwrite.ListDatabasesOutput, error)
	DeleteDatabase(ctx context.Context, params *timestreamwrite.DeleteDatabaseInput,
		optFns ...func(*timestreamwrite.Options)) (*timestreamwrite.DeleteDatabaseOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     TimestreamWriteDatabaseResource,
		Scope:    nuke.Account,
		Resource: &TimestreamWriteDatabase{},
		Lister:   &TimestreamWriteDatabaseLister{},
		// Every table must be deleted before Timestream accepts a database deletion.
		DependsOn: []string{
			TimestreamWriteTableResource,
		},
	})
}

type TimestreamWriteDatabaseLister struct {
	mockSvc TimestreamWriteDatabaseClient
}

func (l *TimestreamWriteDatabaseLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc TimestreamWriteDatabaseClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = timestreamwrite.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := timestreamwrite.NewListDatabasesPaginator(svc, &timestreamwrite.ListDatabasesInput{
		MaxResults: aws.Int32(20),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, db := range resp.Databases {
			resources = append(resources, &TimestreamWriteDatabase{
				svc:          svc,
				Name:         db.DatabaseName,
				ARN:          db.Arn,
				TableCount:   db.TableCount,
				CreationTime: db.CreationTime,
			})
		}
	}

	return resources, nil
}

type TimestreamWriteDatabase struct {
	svc          TimestreamWriteDatabaseClient
	Name         *string
	ARN          *string
	TableCount   int64
	CreationTime *time.Time
}

func (r *TimestreamWriteDatabase) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDatabase(ctx, &timestreamwrite.DeleteDatabaseInput{
		DatabaseName: r.Name,
	})
	return err
}

func (r *TimestreamWriteDatabase) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *TimestreamWriteDatabase) String() string {
	return *r.Name
}
