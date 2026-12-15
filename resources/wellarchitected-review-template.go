package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WellArchitectedReviewTemplateResource = "WellArchitectedReviewTemplate"

func init() {
	registry.Register(&registry.Registration{
		Name:     WellArchitectedReviewTemplateResource,
		Scope:    nuke.Account,
		Resource: &WellArchitectedReviewTemplate{},
		Lister:   &WellArchitectedReviewTemplateLister{},
	})
}

type WellArchitectedReviewTemplateLister struct {
	mockSvc WellArchitectedClient
}

func (l *WellArchitectedReviewTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWellArchitectedClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := wellarchitected.NewListReviewTemplatesPaginator(svc, &wellarchitected.ListReviewTemplatesInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ReviewTemplates {
			template := &resp.ReviewTemplates[i]
			resources = append(resources, &WellArchitectedReviewTemplate{
				svc:          svc,
				accountID:    opts.AccountID,
				ARN:          template.TemplateArn,
				Name:         template.TemplateName,
				Owner:        template.Owner,
				UpdateStatus: string(template.UpdateStatus),
				UpdatedAt:    template.UpdatedAt,
			})
		}
	}

	return resources, nil
}

type WellArchitectedReviewTemplate struct {
	svc          WellArchitectedClient
	accountID    *string
	ARN          *string
	Name         *string
	Owner        *string
	UpdateStatus string
	UpdatedAt    *time.Time
}

func (r *WellArchitectedReviewTemplate) Filter() error {
	return wellArchitectedOwnerFilter(r.Owner, r.accountID)
}

func (r *WellArchitectedReviewTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteReviewTemplate(ctx, &wellarchitected.DeleteReviewTemplateInput{
		TemplateArn: r.ARN,
	})
	return err
}

func (r *WellArchitectedReviewTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WellArchitectedReviewTemplate) String() string {
	return *r.Name
}
