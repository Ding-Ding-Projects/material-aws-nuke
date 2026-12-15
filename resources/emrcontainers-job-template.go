package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/emrcontainers"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const EMRContainersJobTemplateResource = "EMRContainersJobTemplate"

// EMRContainersJobTemplateClient is the interface for the emrcontainers operations used by the EMR on EKS job
// template lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type EMRContainersJobTemplateClient interface {
	ListJobTemplates(ctx context.Context, params *emrcontainers.ListJobTemplatesInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.ListJobTemplatesOutput, error)
	DeleteJobTemplate(ctx context.Context, params *emrcontainers.DeleteJobTemplateInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.DeleteJobTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EMRContainersJobTemplateResource,
		Scope:    nuke.Account,
		Resource: &EMRContainersJobTemplate{},
		Lister:   &EMRContainersJobTemplateLister{},
	})
}

type EMRContainersJobTemplateLister struct {
	mockSvc EMRContainersJobTemplateClient
}

func (l *EMRContainersJobTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EMRContainersJobTemplateClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = emrcontainers.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &emrcontainers.ListJobTemplatesInput{}
	paginator := emrcontainers.NewListJobTemplatesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Templates {
			item := &resp.Templates[i]
			resources = append(resources, &EMRContainersJobTemplate{
				svc:       svc,
				ID:        item.Id,
				ARN:       item.Arn,
				Name:      item.Name,
				CreatedAt: item.CreatedAt,
				Tags:      item.Tags,
			})
		}
	}

	return resources, nil
}

// EMRContainersJobTemplate represents an EMR on EKS job template.
type EMRContainersJobTemplate struct {
	svc       EMRContainersJobTemplateClient
	ID        *string
	ARN       *string
	Name      *string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *EMRContainersJobTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteJobTemplate(ctx, &emrcontainers.DeleteJobTemplateInput{
		Id: r.ID,
	})
	return err
}

func (r *EMRContainersJobTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EMRContainersJobTemplate) String() string {
	return aws.ToString(r.Name)
}
