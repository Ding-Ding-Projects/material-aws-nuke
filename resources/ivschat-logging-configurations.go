package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivschat"
	ivschattypes "github.com/aws/aws-sdk-go-v2/service/ivschat/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSChatLoggingConfigurationResource = "IVSChatLoggingConfiguration"

// IVSChatLoggingConfigurationClient is the subset of the Amazon IVS Chat API used by the logging configuration lister and resource.
type IVSChatLoggingConfigurationClient interface {
	ListLoggingConfigurations(ctx context.Context, params *ivschat.ListLoggingConfigurationsInput,
		optFns ...func(*ivschat.Options)) (*ivschat.ListLoggingConfigurationsOutput, error)
	DeleteLoggingConfiguration(ctx context.Context, params *ivschat.DeleteLoggingConfigurationInput,
		optFns ...func(*ivschat.Options)) (*ivschat.DeleteLoggingConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSChatLoggingConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSChatLoggingConfiguration{},
		Lister:   &IVSChatLoggingConfigurationLister{},
		// Rooms reference logging configurations, so remove rooms first.
		DependsOn: []string{
			IVSChatRoomResource,
		},
	})
}

type IVSChatLoggingConfigurationLister struct {
	mockSvc IVSChatLoggingConfigurationClient
}

func (l *IVSChatLoggingConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSChatLoggingConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivschat.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivschat.NewListLoggingConfigurationsPaginator(svc, &ivschat.ListLoggingConfigurationsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.LoggingConfigurations {
			resources = append(resources, &IVSChatLoggingConfiguration{
				svc:        svc,
				ID:         item.Id,
				ARN:        item.Arn,
				Name:       item.Name,
				State:      string(item.State),
				CreateTime: item.CreateTime,
				Tags:       item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSChatLoggingConfiguration struct {
	svc        IVSChatLoggingConfigurationClient
	ID         *string
	ARN        *string
	Name       *string
	State      string
	CreateTime *time.Time
	Tags       map[string]string
}

func (r *IVSChatLoggingConfiguration) Filter() error {
	if r.State == string(ivschattypes.LoggingConfigurationStateDeleting) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *IVSChatLoggingConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLoggingConfiguration(ctx, &ivschat.DeleteLoggingConfigurationInput{
		Identifier: r.ARN,
	})
	return err
}

func (r *IVSChatLoggingConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSChatLoggingConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
