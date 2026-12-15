package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cleanrooms"
	cleanroomstypes "github.com/aws/aws-sdk-go-v2/service/cleanrooms/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CleanRoomsIDMappingTableResource = "CleanRoomsIDMappingTable"

// CleanRoomsIDMappingTableClient is the interface for the cleanrooms operations used by the Clean Rooms ID
// mapping table lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type CleanRoomsIDMappingTableClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListIdMappingTables(ctx context.Context, params *cleanrooms.ListIdMappingTablesInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListIdMappingTablesOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteIdMappingTable(ctx context.Context, params *cleanrooms.DeleteIdMappingTableInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteIdMappingTableOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsIDMappingTableResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsIDMappingTable{},
		Lister:   &CleanRoomsIDMappingTableLister{},
	})
}

type CleanRoomsIDMappingTableLister struct {
	mockSvc CleanRoomsIDMappingTableClient
}

func (l *CleanRoomsIDMappingTableLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsIDMappingTableClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = cleanrooms.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &cleanrooms.ListMembershipsInput{}
	parentPaginator := cleanrooms.NewListMembershipsPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.MembershipSummaries {
			p := &parentPage.MembershipSummaries[i]
			if p.Status != cleanroomstypes.MembershipStatusActive {
				continue
			}
			parents = append(parents, aws.ToString(p.Id))
		}
	}

	for _, parent := range parents {
		params := &cleanrooms.ListIdMappingTablesInput{
			MembershipIdentifier: aws.String(parent),
		}
		paginator := cleanrooms.NewListIdMappingTablesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.IdMappingTableSummaries {
				item := &resp.IdMappingTableSummaries[i]
				tags := map[string]string{}
				tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms ID mapping table: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}

				resources = append(resources, &CleanRoomsIDMappingTable{
					svc:             svc,
					ID:              item.Id,
					ARN:             item.Arn,
					Name:            item.Name,
					MembershipID:    item.MembershipId,
					CollaborationID: item.CollaborationId,
					CreatedAt:       item.CreateTime,
					Tags:            tags,
				})
			}
		}
	}

	return resources, nil
}

// CleanRoomsIDMappingTable represents a Clean Rooms ID mapping table.
type CleanRoomsIDMappingTable struct {
	svc             CleanRoomsIDMappingTableClient
	ID              *string
	ARN             *string
	Name            *string
	MembershipID    *string
	CollaborationID *string
	CreatedAt       *time.Time
	Tags            map[string]string
}

func (r *CleanRoomsIDMappingTable) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIdMappingTable(ctx, &cleanrooms.DeleteIdMappingTableInput{
		IdMappingTableIdentifier: r.ID,
		MembershipIdentifier:     r.MembershipID,
	})
	return err
}

func (r *CleanRoomsIDMappingTable) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsIDMappingTable) String() string {
	return aws.ToString(r.Name)
}
