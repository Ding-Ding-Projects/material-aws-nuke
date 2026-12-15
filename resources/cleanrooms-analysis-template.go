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

const CleanRoomsAnalysisTemplateResource = "CleanRoomsAnalysisTemplate"

// CleanRoomsAnalysisTemplateClient is the interface for the cleanrooms operations used by the Clean Rooms
// analysis template lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type CleanRoomsAnalysisTemplateClient interface {
	ListMemberships(ctx context.Context, params *cleanrooms.ListMembershipsInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListMembershipsOutput, error)
	ListAnalysisTemplates(ctx context.Context, params *cleanrooms.ListAnalysisTemplatesInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListAnalysisTemplatesOutput, error)
	ListTagsForResource(ctx context.Context, params *cleanrooms.ListTagsForResourceInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.ListTagsForResourceOutput, error)
	DeleteAnalysisTemplate(ctx context.Context, params *cleanrooms.DeleteAnalysisTemplateInput,
		optFns ...func(*cleanrooms.Options)) (*cleanrooms.DeleteAnalysisTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CleanRoomsAnalysisTemplateResource,
		Scope:    nuke.Account,
		Resource: &CleanRoomsAnalysisTemplate{},
		Lister:   &CleanRoomsAnalysisTemplateLister{},
	})
}

type CleanRoomsAnalysisTemplateLister struct {
	mockSvc CleanRoomsAnalysisTemplateClient
}

func (l *CleanRoomsAnalysisTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CleanRoomsAnalysisTemplateClient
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
		params := &cleanrooms.ListAnalysisTemplatesInput{
			MembershipIdentifier: aws.String(parent),
		}
		paginator := cleanrooms.NewListAnalysisTemplatesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.AnalysisTemplateSummaries {
				item := &resp.AnalysisTemplateSummaries[i]
				tags := map[string]string{}
				tagsResp, err := svc.ListTagsForResource(ctx, &cleanrooms.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Clean Rooms analysis template: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}

				resources = append(resources, &CleanRoomsAnalysisTemplate{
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

// CleanRoomsAnalysisTemplate represents a Clean Rooms analysis template.
type CleanRoomsAnalysisTemplate struct {
	svc             CleanRoomsAnalysisTemplateClient
	ID              *string
	ARN             *string
	Name            *string
	MembershipID    *string
	CollaborationID *string
	CreatedAt       *time.Time
	Tags            map[string]string
}

func (r *CleanRoomsAnalysisTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAnalysisTemplate(ctx, &cleanrooms.DeleteAnalysisTemplateInput{
		AnalysisTemplateIdentifier: r.ID,
		MembershipIdentifier:       r.MembershipID,
	})
	return err
}

func (r *CleanRoomsAnalysisTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CleanRoomsAnalysisTemplate) String() string {
	return aws.ToString(r.Name)
}
