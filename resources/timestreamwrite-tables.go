package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/timestreamwrite"
	timestreamwritetypes "github.com/aws/aws-sdk-go-v2/service/timestreamwrite/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const TimestreamWriteTableResource = "TimestreamWriteTable"

// TimestreamWriteTableClient is the subset of the Timestream Write API used by the table lister and
// resource.
type TimestreamWriteTableClient interface {
	ListDatabases(ctx context.Context, params *timestreamwrite.ListDatabasesInput,
		optFns ...func(*timestreamwrite.Options)) (*timestreamwrite.ListDatabasesOutput, error)
	ListTables(ctx context.Context, params *timestreamwrite.ListTablesInput,
		optFns ...func(*timestreamwrite.Options)) (*timestreamwrite.ListTablesOutput, error)
	DeleteTable(ctx context.Context, params *timestreamwrite.DeleteTableInput,
		optFns ...func(*timestreamwrite.Options)) (*timestreamwrite.DeleteTableOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     TimestreamWriteTableResource,
		Scope:    nuke.Account,
		Resource: &TimestreamWriteTable{},
		Lister:   &TimestreamWriteTableLister{},
	})
}

type TimestreamWriteTableLister struct {
	mockSvc TimestreamWriteTableClient
}

func (l *TimestreamWriteTableLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc TimestreamWriteTableClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = timestreamwrite.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	dbPaginator := timestreamwrite.NewListDatabasesPaginator(svc, &timestreamwrite.ListDatabasesInput{
		MaxResults: aws.Int32(20),
	})

	for dbPaginator.HasMorePages() {
		dbResp, err := dbPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, db := range dbResp.Databases {
			paginator := timestreamwrite.NewListTablesPaginator(svc, &timestreamwrite.ListTablesInput{
				DatabaseName: db.DatabaseName,
				MaxResults:   aws.Int32(20),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for _, table := range resp.Tables {
					resources = append(resources, &TimestreamWriteTable{
						svc:          svc,
						Name:         table.TableName,
						DatabaseName: table.DatabaseName,
						ARN:          table.Arn,
						Status:       string(table.TableStatus),
						CreationTime: table.CreationTime,
					})
				}
			}
		}
	}

	return resources, nil
}

type TimestreamWriteTable struct {
	svc          TimestreamWriteTableClient
	Name         *string
	DatabaseName *string
	ARN          *string
	Status       string
	CreationTime *time.Time
}

func (r *TimestreamWriteTable) Filter() error {
	if r.Status == string(timestreamwritetypes.TableStatusDeleting) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *TimestreamWriteTable) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTable(ctx, &timestreamwrite.DeleteTableInput{
		DatabaseName: r.DatabaseName,
		TableName:    r.Name,
	})
	return err
}

func (r *TimestreamWriteTable) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *TimestreamWriteTable) String() string {
	return fmt.Sprintf("%s -> %s", aws.ToString(r.DatabaseName), aws.ToString(r.Name))
}
