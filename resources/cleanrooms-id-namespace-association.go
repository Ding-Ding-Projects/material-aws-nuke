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

const CleanRoomsIDNamespaceAssociationResource = "CleanRoomsIDNamespaceAssociation"

// CleanRoomsIDNamespaceAssociationClient is the interface for the cleanrooms operations used by the Clean Rooms
// ID namespace association lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type CleanRoomsIDNamespaceAssociationClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListIdNamespaceAssociations(ctx context.Context, params *cleanrooms.ListIdNamespaceAssociationsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListIdNamespaceAssociationsOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteIdNamespaceAssociation(ctx context.Context, params *cleanrooms.DeleteIdNamespaceAssociationInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteIdNamespaceAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsIDNamespaceAssociationResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsIDNamespaceAssociation{},
		Lister:   &CleanRoomsIDNamespaceAssociationLister{},
		DependsOn: []string{
			CleanRoomsIDMappingTableResource,
		},
	})
}

type CleanRoomsIDNamespaceAssociationLister struct {
	mockSvc CleanRoomsIDNamespaceAssociationClient
}

func (l *CleanRoomsIDNamespaceAssociationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsIDNamespaceAssociationClient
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
		params := &cleanrooms.ListIdNamespaceAssociationsInput{
			MembershipIdentifier: aws.String(parent),
		}
		paginator := cleanrooms.NewListIdNamespaceAssociationsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.IdNamespaceAssociationSummaries {
				item := &resp.IdNamespaceAssociationSummaries[i]
				tags := map[string]string{}
				tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms ID namespace association: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}

				resources = append(resources, &CleanRoomsIDNamespaceAssociation{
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

// CleanRoomsIDNamespaceAssociation represents a Clean Rooms ID namespace association.
type CleanRoomsIDNamespaceAssociation struct {
	svc             CleanRoomsIDNamespaceAssociationClient
	ID              *string
	ARN             *string
	Name            *string
	MembershipID    *string
	CollaborationID *string
	CreatedAt       *time.Time
	Tags            map[string]string
}

func (r *CleanRoomsIDNamespaceAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIdNamespaceAssociation(ctx, &cleanrooms.DeleteIdNamespaceAssociationInput{
		IdNamespaceAssociationIdentifier: r.ID,
		MembershipIdentifier:             r.MembershipID,
	})
	return err
}

func (r *CleanRoomsIDNamespaceAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsIDNamespaceAssociation) String() string {
	return aws.ToString(r.Name)
}
