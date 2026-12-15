package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cleanrooms"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CleanRoomsConfiguredTableResource = "CleanRoomsConfiguredTable"

// CleanRoomsConfiguredTableClient is the interface for the cleanrooms operations used by the Clean Rooms
// configured table lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type CleanRoomsConfiguredTableClient interface {
	ListConfiguredTables(ctx context.Context, params *cleanrooms.ListConfiguredTablesInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListConfiguredTablesOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteConfiguredTable(ctx context.Context, params *cleanrooms.DeleteConfiguredTableInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteConfiguredTableOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsConfiguredTableResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsConfiguredTable{},
		Lister:   &CleanRoomsConfiguredTableLister{},
		DependsOn: []string{
			CleanRoomsConfiguredTableAssociationResource,
		},
	})
}

type CleanRoomsConfiguredTableLister struct {
	mockSvc CleanRoomsConfiguredTableClient
}

func (l *CleanRoomsConfiguredTableLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsConfiguredTableClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = cleanrooms.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &cleanrooms.ListConfiguredTablesInput{}
	paginator := cleanrooms.NewListConfiguredTablesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ConfiguredTableSummaries {
			item := &resp.ConfiguredTableSummaries[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
				ResourceArn: item.Arn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms configured table: %s",
					aws.ToString(item.Arn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &CleanRoomsConfiguredTable{
				svc:            svc,
				ID:             item.Id,
				ARN:            item.Arn,
				Name:           item.Name,
				TableType:      string(item.TableType),
				AnalysisMethod: string(item.AnalysisMethod),
				CreatedAt:      item.CreateTime,
				Tags:           tags,
			})
		}
	}

	return resources, nil
}

// CleanRoomsConfiguredTable represents a Clean Rooms configured table.
type CleanRoomsConfiguredTable struct {
	svc            CleanRoomsConfiguredTableClient
	ID             *string
	ARN            *string
	Name           *string
	TableType      string
	AnalysisMethod string
	CreatedAt      *time.Time
	Tags           map[string]string
}

func (r *CleanRoomsConfiguredTable) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConfiguredTable(ctx, &cleanrooms.DeleteConfiguredTableInput{
		ConfiguredTableIdentifier: r.ID,
	})
	return err
}

func (r *CleanRoomsConfiguredTable) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsConfiguredTable) String() string {
	return aws.ToString(r.Name)
}
