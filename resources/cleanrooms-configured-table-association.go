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

const CleanRoomsConfiguredTableAssociationResource = "CleanRoomsConfiguredTableAssociation"

// CleanRoomsConfiguredTableAssociationClient is the interface for the cleanrooms operations used by the Clean
// Rooms configured table association lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type CleanRoomsConfiguredTableAssociationClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListConfiguredTableAssociations(ctx context.Context, params *cleanrooms.ListConfiguredTableAssociationsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListConfiguredTableAssociationsOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteConfiguredTableAssociation(ctx context.Context, params *cleanrooms.DeleteConfiguredTableAssociationInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteConfiguredTableAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsConfiguredTableAssociationResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsConfiguredTableAssociation{},
		Lister:   &CleanRoomsConfiguredTableAssociationLister{},
	})
}

type CleanRoomsConfiguredTableAssociationLister struct {
	mockSvc CleanRoomsConfiguredTableAssociationClient
}

func (l *CleanRoomsConfiguredTableAssociationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsConfiguredTableAssociationClient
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
		params := &cleanrooms.ListConfiguredTableAssociationsInput{
			MembershipIdentifier: aws.String(parent),
		}
		paginator := cleanrooms.NewListConfiguredTableAssociationsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.ConfiguredTableAssociationSummaries {
				item := &resp.ConfiguredTableAssociationSummaries[i]
				tags := map[string]string{}
				tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms configured table association: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}

				resources = append(resources, &CleanRoomsConfiguredTableAssociation{
					svc:               svc,
					ID:                item.Id,
					ARN:               item.Arn,
					Name:              item.Name,
					MembershipID:      item.MembershipId,
					ConfiguredTableID: item.ConfiguredTableId,
					CreatedAt:         item.CreateTime,
					Tags:              tags,
				})
			}
		}
	}

	return resources, nil
}

// CleanRoomsConfiguredTableAssociation represents a Clean Rooms configured table association.
type CleanRoomsConfiguredTableAssociation struct {
	svc               CleanRoomsConfiguredTableAssociationClient
	ID                *string
	ARN               *string
	Name              *string
	MembershipID      *string
	ConfiguredTableID *string
	CreatedAt         *time.Time
	Tags              map[string]string
}

func (r *CleanRoomsConfiguredTableAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConfiguredTableAssociation(ctx, &cleanrooms.DeleteConfiguredTableAssociationInput{
		ConfiguredTableAssociationIdentifier: r.ID,
		MembershipIdentifier:                 r.MembershipID,
	})
	return err
}

func (r *CleanRoomsConfiguredTableAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsConfiguredTableAssociation) String() string {
	return aws.ToString(r.Name)
}
