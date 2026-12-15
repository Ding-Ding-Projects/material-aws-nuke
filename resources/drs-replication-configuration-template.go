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

const DRSReplicationConfigurationTemplateResource = "DRSReplicationConfigurationTemplate"

// DRSReplicationConfigurationTemplateClient is the interface for the drs operations used by the Elastic Disaster
// Recovery replication configuration template lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type DRSReplicationConfigurationTemplateClient interface {
	DescribeReplicationConfigurationTemplates(ctx context.Context, params *drs.DescribeReplicationConfigurationTemplatesInput,
		optFns ...func(*drs.Options)) (*drs.DescribeReplicationConfigurationTemplatesOutput, error)
	DeleteReplicationConfigurationTemplate(ctx context.Context, params *drs.DeleteReplicationConfigurationTemplateInput,
		optFns ...func(*drs.Options)) (*drs.DeleteReplicationConfigurationTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DRSReplicationConfigurationTemplateResource,
		Scope:    nuke.Account,
		Resource: &DRSReplicationConfigurationTemplate{},
		Lister:   &DRSReplicationConfigurationTemplateLister{},
		DependsOn: []string{
			DRSSourceServerResource,
		},
	})
}

type DRSReplicationConfigurationTemplateLister struct {
	mockSvc DRSReplicationConfigurationTemplateClient
}

func (l *DRSReplicationConfigurationTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DRSReplicationConfigurationTemplateClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = drs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &drs.DescribeReplicationConfigurationTemplatesInput{}
	paginator := drs.NewDescribeReplicationConfigurationTemplatesPaginator(svc, params)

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
			resources = append(resources, &DRSReplicationConfigurationTemplate{
				svc:  svc,
				ID:   item.ReplicationConfigurationTemplateID,
				ARN:  item.Arn,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

// DRSReplicationConfigurationTemplate represents an Elastic Disaster Recovery replication configuration template.
type DRSReplicationConfigurationTemplate struct {
	svc  DRSReplicationConfigurationTemplateClient
	ID   *string
	ARN  *string
	Tags map[string]string
}

func (r *DRSReplicationConfigurationTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteReplicationConfigurationTemplate(ctx, &drs.DeleteReplicationConfigurationTemplateInput{
		ReplicationConfigurationTemplateID: r.ID,
	})
	return err
}

func (r *DRSReplicationConfigurationTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DRSReplicationConfigurationTemplate) String() string {
	return aws.ToString(r.ID)
}
