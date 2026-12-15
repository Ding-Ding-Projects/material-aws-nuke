package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cleanrooms"
	cleanroomstypes "github.com/aws/aws-sdk-go-v2/service/cleanrooms/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CleanRoomsMembershipResource = "CleanRoomsMembership"

// CleanRoomsMembershipClient is the interface for the cleanrooms operations used by the Clean Rooms membership
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type CleanRoomsMembershipClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteMembership(ctx context.Context, params *cleanrooms.DeleteMembershipInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteMembershipOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsMembershipResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsMembership{},
		Lister:   &CleanRoomsMembershipLister{},
		DependsOn: []string{
			CleanRoomsConfiguredTableAssociationResource,
			CleanRoomsAnalysisTemplateResource,
			CleanRoomsPrivacyBudgetTemplateResource,
			CleanRoomsIDMappingTableResource,
			CleanRoomsIDNamespaceAssociationResource,
			CleanRoomsConfiguredAudienceModelAssociationResource,
		},
	})
}

type CleanRoomsMembershipLister struct {
	mockSvc CleanRoomsMembershipClient
}

func (l *CleanRoomsMembershipLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsMembershipClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = cleanrooms.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &cleanrooms.ListMembershipsInput{}
	paginator := cleanrooms.NewListMembershipsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.MembershipSummaries {
			item := &resp.MembershipSummaries[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
				ResourceArn: item.Arn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms membership: %s",
					aws.ToString(item.Arn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &CleanRoomsMembership{
				svc:                           svc,
				ID:                            item.Id,
				ARN:                           item.Arn,
				CollaborationID:               item.CollaborationId,
				CollaborationName:             item.CollaborationName,
				CollaborationCreatorAccountID: item.CollaborationCreatorAccountId,
				Status:                        string(item.Status),
				CreatedAt:                     item.CreateTime,
				accountID:                     opts.AccountID,
				Tags:                          tags,
			})
		}
	}

	return resources, nil
}

// CleanRoomsMembership represents a Clean Rooms membership.
type CleanRoomsMembership struct {
	svc                           CleanRoomsMembershipClient
	ID                            *string
	ARN                           *string
	CollaborationID               *string
	CollaborationName             *string
	CollaborationCreatorAccountID *string
	Status                        string
	CreatedAt                     *time.Time
	accountID                     *string
	Tags                          map[string]string
}

func (r *CleanRoomsMembership) Filter() error {
	if r.Status != string(cleanroomstypes.MembershipStatusActive) {
		return fmt.Errorf("membership is no longer active")
	}
	if aws.ToString(r.CollaborationCreatorAccountID) == aws.ToString(r.accountID) {
		return fmt.Errorf("membership of a collaboration this account created is removed with the collaboration")
	}
	return nil
}

func (r *CleanRoomsMembership) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMembership(ctx, &cleanrooms.DeleteMembershipInput{
		MembershipIdentifier: r.ID,
	})
	return err
}

func (r *CleanRoomsMembership) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsMembership) String() string {
	return aws.ToString(r.CollaborationName)
}
