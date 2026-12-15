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

const CleanRoomsPrivacyBudgetTemplateResource = "CleanRoomsPrivacyBudgetTemplate"

// CleanRoomsPrivacyBudgetTemplateClient is the interface for the cleanrooms operations used by the Clean Rooms
// privacy budget template lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type CleanRoomsPrivacyBudgetTemplateClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListPrivacyBudgetTemplates(ctx context.Context, params *cleanrooms.ListPrivacyBudgetTemplatesInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListPrivacyBudgetTemplatesOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeletePrivacyBudgetTemplate(ctx context.Context, params *cleanrooms.DeletePrivacyBudgetTemplateInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeletePrivacyBudgetTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsPrivacyBudgetTemplateResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsPrivacyBudgetTemplate{},
		Lister:   &CleanRoomsPrivacyBudgetTemplateLister{},
	})
}

type CleanRoomsPrivacyBudgetTemplateLister struct {
	mockSvc CleanRoomsPrivacyBudgetTemplateClient
}

func (l *CleanRoomsPrivacyBudgetTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsPrivacyBudgetTemplateClient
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
		params := &cleanrooms.ListPrivacyBudgetTemplatesInput{
			MembershipIdentifier: aws.String(parent),
		}
		paginator := cleanrooms.NewListPrivacyBudgetTemplatesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.PrivacyBudgetTemplateSummaries {
				item := &resp.PrivacyBudgetTemplateSummaries[i]
				tags := map[string]string{}
				tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms privacy budget template: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}

				resources = append(resources, &CleanRoomsPrivacyBudgetTemplate{
					svc:               svc,
					ID:                item.Id,
					ARN:               item.Arn,
					MembershipID:      item.MembershipId,
					CollaborationID:   item.CollaborationId,
					PrivacyBudgetType: string(item.PrivacyBudgetType),
					CreatedAt:         item.CreateTime,
					Tags:              tags,
				})
			}
		}
	}

	return resources, nil
}

// CleanRoomsPrivacyBudgetTemplate represents a Clean Rooms privacy budget template.
type CleanRoomsPrivacyBudgetTemplate struct {
	svc               CleanRoomsPrivacyBudgetTemplateClient
	ID                *string
	ARN               *string
	MembershipID      *string
	CollaborationID   *string
	PrivacyBudgetType string
	CreatedAt         *time.Time
	Tags              map[string]string
}

func (r *CleanRoomsPrivacyBudgetTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePrivacyBudgetTemplate(ctx, &cleanrooms.DeletePrivacyBudgetTemplateInput{
		PrivacyBudgetTemplateIdentifier: r.ID,
		MembershipIdentifier:            r.MembershipID,
	})
	return err
}

func (r *CleanRoomsPrivacyBudgetTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsPrivacyBudgetTemplate) String() string {
	return aws.ToString(r.ID)
}
