package resources

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/drs"
	drstypes "github.com/aws/aws-sdk-go-v2/service/drs/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DRSLaunchConfigurationTemplateResource = "DRSLaunchConfigurationTemplate"

// DRSLaunchConfigurationTemplateClient is the interface for the drs operations used by the Elastic Disaster
// Recovery launch configuration template lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type DRSLaunchConfigurationTemplateClient interface {
	DescribeLaunchConfigurationTemplates(ctx context.Context, params *drs.DescribeLaunchConfigurationTemplatesInput,
		optFns ...func(*drs.Options)) (*drs.DescribeLaunchConfigurationTemplatesOutput, error)
	DeleteLaunchConfigurationTemplate(ctx context.Context, params *drs.DeleteLaunchConfigurationTemplateInput,
		optFns ...func(*drs.Options)) (*drs.DeleteLaunchConfigurationTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DRSLaunchConfigurationTemplateResource,
		Scope:    nuke.Account,
		Resource: &DRSLaunchConfigurationTemplate{},
		Lister:   &DRSLaunchConfigurationTemplateLister{},
		DependsOn: []string{
			DRSSourceServerResource,
		},
	})
}

type DRSLaunchConfigurationTemplateLister struct {
	mockSvc DRSLaunchConfigurationTemplateClient
}

func (l *DRSLaunchConfigurationTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DRSLaunchConfigurationTemplateClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = drs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &drs.DescribeLaunchConfigurationTemplatesInput{}
	paginator := drs.NewDescribeLaunchConfigurationTemplatesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			var ignored *drstypes.UninitializedAccountException
			if errors.As(err, &ignored) {
				return resources, nil
			}
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &DRSLaunchConfigurationTemplate{
				svc:  svc,
				ID:   item.LaunchConfigurationTemplateID,
				ARN:  item.Arn,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

// DRSLaunchConfigurationTemplate represents an Elastic Disaster Recovery launch configuration template.
type DRSLaunchConfigurationTemplate struct {
	svc  DRSLaunchConfigurationTemplateClient
	ID   *string
	ARN  *string
	Tags map[string]string
}

func (r *DRSLaunchConfigurationTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLaunchConfigurationTemplate(ctx, &drs.DeleteLaunchConfigurationTemplateInput{
		LaunchConfigurationTemplateID: r.ID,
	})
	return err
}

func (r *DRSLaunchConfigurationTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DRSLaunchConfigurationTemplate) String() string {
	return aws.ToString(r.ID)
}
