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

const CleanRoomsConfiguredAudienceModelAssociationResource = "CleanRoomsConfiguredAudienceModelAssociation"

// CleanRoomsConfiguredAudienceModelAssociationClient is the interface for the cleanrooms operations used by the
// Clean Rooms configured audience model association lister and resource. It exists so the List and Remove paths
// can be exercised with a mock.
type CleanRoomsConfiguredAudienceModelAssociationClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListConfiguredAudienceModelAssociations(ctx context.Context, params *cleanrooms.ListConfiguredAudienceModelAssociationsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListConfiguredAudienceModelAssociationsOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteConfiguredAudienceModelAssociation(ctx context.Context, params *cleanrooms.DeleteConfiguredAudienceModelAssociationInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteConfiguredAudienceModelAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsConfiguredAudienceModelAssociationResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsConfiguredAudienceModelAssociation{},
		Lister:   &CleanRoomsConfiguredAudienceModelAssociationLister{},
	})
}

type CleanRoomsConfiguredAudienceModelAssociationLister struct {
	mockSvc CleanRoomsConfiguredAudienceModelAssociationClient
}

func (l *CleanRoomsConfiguredAudienceModelAssociationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsConfiguredAudienceModelAssociationClient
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
		params := &cleanrooms.ListConfiguredAudienceModelAssociationsInput{
			MembershipIdentifier: aws.String(parent),
		}
		paginator := cleanrooms.NewListConfiguredAudienceModelAssociationsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.ConfiguredAudienceModelAssociationSummaries {
				item := &resp.ConfiguredAudienceModelAssociationSummaries[i]
				tags := map[string]string{}
				tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms configured audience model association: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}

				resources = append(resources, &CleanRoomsConfiguredAudienceModelAssociation{
					svc:                        svc,
					ID:                         item.Id,
					ARN:                        item.Arn,
					Name:                       item.Name,
					MembershipID:               item.MembershipId,
					CollaborationID:            item.CollaborationId,
					ConfiguredAudienceModelARN: item.ConfiguredAudienceModelArn,
					CreatedAt:                  item.CreateTime,
					Tags:                       tags,
				})
			}
		}
	}

	return resources, nil
}

// CleanRoomsConfiguredAudienceModelAssociation represents a Clean Rooms configured audience model association.
type CleanRoomsConfiguredAudienceModelAssociation struct {
	svc                        CleanRoomsConfiguredAudienceModelAssociationClient
	ID                         *string
	ARN                        *string
	Name                       *string
	MembershipID               *string
	CollaborationID            *string
	ConfiguredAudienceModelARN *string
	CreatedAt                  *time.Time
	Tags                       map[string]string
}

func (r *CleanRoomsConfiguredAudienceModelAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConfiguredAudienceModelAssociation(ctx, &cleanrooms.DeleteConfiguredAudienceModelAssociationInput{
		ConfiguredAudienceModelAssociationIdentifier: r.ID,
		MembershipIdentifier:                         r.MembershipID,
	})
	return err
}

func (r *CleanRoomsConfiguredAudienceModelAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsConfiguredAudienceModelAssociation) String() string {
	return aws.ToString(r.Name)
}
