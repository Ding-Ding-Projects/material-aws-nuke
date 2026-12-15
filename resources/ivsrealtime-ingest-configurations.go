package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSRealTimeIngestConfigurationResource = "IVSRealTimeIngestConfiguration"

// IVSRealTimeIngestConfigurationClient is the subset of the Amazon IVS Real-Time Streaming API used by the ingest configuration
// lister and resource.
type IVSRealTimeIngestConfigurationClient interface {
	ListIngestConfigurations(ctx context.Context, params *ivsrealtime.ListIngestConfigurationsInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.ListIngestConfigurationsOutput, error)
	DeleteIngestConfiguration(ctx context.Context, params *ivsrealtime.DeleteIngestConfigurationInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteIngestConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRealTimeIngestConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSRealTimeIngestConfiguration{},
		Lister:   &IVSRealTimeIngestConfigurationLister{},
	})
}

type IVSRealTimeIngestConfigurationLister struct {
	mockSvc IVSRealTimeIngestConfigurationClient
}

func (l *IVSRealTimeIngestConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRealTimeIngestConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivsrealtime.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivsrealtime.NewListIngestConfigurationsPaginator(svc, &ivsrealtime.ListIngestConfigurationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.IngestConfigurations {
			resources = append(resources, &IVSRealTimeIngestConfiguration{
				svc:            svc,
				ARN:            item.Arn,
				Name:           item.Name,
				StageARN:       item.StageArn,
				State:          string(item.State),
				IngestProtocol: string(item.IngestProtocol),
				UserID:         item.UserId,
			})
		}
	}

	return resources, nil
}

type IVSRealTimeIngestConfiguration struct {
	svc            IVSRealTimeIngestConfigurationClient
	ARN            *string
	Name           *string
	StageARN       *string
	State          string
	IngestProtocol string
	UserID         *string
}

// Remove deletes the ingest configuration with Force set, so a publisher that is still streaming
// is disconnected rather than blocking the delete.
func (r *IVSRealTimeIngestConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIngestConfiguration(ctx, &ivsrealtime.DeleteIngestConfigurationInput{
		Arn:   r.ARN,
		Force: true,
	})
	return err
}

func (r *IVSRealTimeIngestConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRealTimeIngestConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
