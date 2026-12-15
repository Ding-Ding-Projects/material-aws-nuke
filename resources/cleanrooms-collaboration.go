package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cleanrooms"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CleanRoomsCollaborationResource = "CleanRoomsCollaboration"

// CleanRoomsCollaborationClient is the interface for the cleanrooms operations used by the Clean Rooms
// collaboration lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type CleanRoomsCollaborationClient interface {
	ListCollaborations(ctx context.Context, params *cleanrooms.ListCollaborationsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListCollaborationsOutput, error)
	DeleteCollaboration(ctx context.Context, params *cleanrooms.DeleteCollaborationInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteCollaborationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsCollaborationResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsCollaboration{},
		Lister:   &CleanRoomsCollaborationLister{},
		DependsOn: []string{
			CleanRoomsMembershipResource,
			CleanRoomsConfiguredTableAssociationResource,
			CleanRoomsAnalysisTemplateResource,
			CleanRoomsPrivacyBudgetTemplateResource,
			CleanRoomsIDMappingTableResource,
			CleanRoomsIDNamespaceAssociationResource,
			CleanRoomsConfiguredAudienceModelAssociationResource,
		},
	})
}

type CleanRoomsCollaborationLister struct {
	mockSvc CleanRoomsCollaborationClient
}

func (l *CleanRoomsCollaborationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsCollaborationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = cleanrooms.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &cleanrooms.ListCollaborationsInput{}
	paginator := cleanrooms.NewListCollaborationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.CollaborationList {
			item := &resp.CollaborationList[i]
			resources = append(resources, &CleanRoomsCollaboration{
				svc:              svc,
				ID:               item.Id,
				ARN:              item.Arn,
				Name:             item.Name,
				CreatorAccountID: item.CreatorAccountId,
				MemberStatus:     string(item.MemberStatus),
				CreatedAt:        item.CreateTime,
				accountID:        opts.AccountID,
			})
		}
	}

	return resources, nil
}

// CleanRoomsCollaboration represents a Clean Rooms collaboration.
type CleanRoomsCollaboration struct {
	svc              CleanRoomsCollaborationClient
	ID               *string
	ARN              *string
	Name             *string
	CreatorAccountID *string
	MemberStatus     string
	CreatedAt        *time.Time
	accountID        *string
}

func (r *CleanRoomsCollaboration) Filter() error {
	if aws.ToString(r.CreatorAccountID) != aws.ToString(r.accountID) {
		return fmt.Errorf("only the account that created the collaboration can delete it")
	}
	return nil
}

func (r *CleanRoomsCollaboration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCollaboration(ctx, &cleanrooms.DeleteCollaborationInput{
		CollaborationIdentifier: r.ID,
	})
	return err
}

func (r *CleanRoomsCollaboration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsCollaboration) String() string {
	return aws.ToString(r.Name)
}
