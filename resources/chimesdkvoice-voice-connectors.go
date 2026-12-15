package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKVoiceConnectorResource = "ChimeSDKVoiceConnector"

// ChimeSDKVoiceConnectorClient is the subset of the Chime SDK Voice API used by the Voice Connector
// lister and resource, so both can be exercised with a mock.
type ChimeSDKVoiceConnectorClient interface {
	ListVoiceConnectors(ctx context.Context, params *chimesdkvoice.ListVoiceConnectorsInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListVoiceConnectorsOutput, error)
	DeleteVoiceConnector(ctx context.Context, params *chimesdkvoice.DeleteVoiceConnectorInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteVoiceConnectorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKVoiceConnectorResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKVoiceConnector{},
		Lister:   &ChimeSDKVoiceConnectorLister{},
		// A Voice Connector cannot be deleted while it is in a group, has phone numbers associated
		// or is the target of a SIP rule, so those are handled first.
		DependsOn: []string{
			ChimeSDKVoiceConnectorGroupResource,
			ChimeSDKVoicePhoneNumberResource,
			ChimeSDKVoiceSIPRuleResource,
		},
	})
}

type ChimeSDKVoiceConnectorLister struct {
	mockSvc ChimeSDKVoiceConnectorClient
}

func (l *ChimeSDKVoiceConnectorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKVoiceConnectorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkvoice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkvoice.NewListVoiceConnectorsPaginator(svc, &chimesdkvoice.ListVoiceConnectorsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.VoiceConnectors {
			vc := &resp.VoiceConnectors[i]
			resources = append(resources, &ChimeSDKVoiceConnector{
				svc:               svc,
				ID:                vc.VoiceConnectorId,
				ARN:               vc.VoiceConnectorArn,
				Name:              vc.Name,
				AwsRegion:         string(vc.AwsRegion),
				OutboundHostName:  vc.OutboundHostName,
				RequireEncryption: vc.RequireEncryption,
				CreatedAt:         vc.CreatedTimestamp,
			})
		}
	}

	return resources, nil
}

type ChimeSDKVoiceConnector struct {
	svc               ChimeSDKVoiceConnectorClient
	ID                *string
	ARN               *string
	Name              *string
	AwsRegion         string
	OutboundHostName  *string
	RequireEncryption *bool
	CreatedAt         *time.Time
}

func (r *ChimeSDKVoiceConnector) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVoiceConnector(ctx, &chimesdkvoice.DeleteVoiceConnectorInput{
		VoiceConnectorId: r.ID,
	})
	return err
}

func (r *ChimeSDKVoiceConnector) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKVoiceConnector) String() string {
	return *r.Name
}
