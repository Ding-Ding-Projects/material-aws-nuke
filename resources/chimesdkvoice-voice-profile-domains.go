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

const ChimeSDKVoiceProfileDomainResource = "ChimeSDKVoiceProfileDomain"

// ChimeSDKVoiceProfileDomainClient is the subset of the Chime SDK Voice API used by the voice profile
// domain lister and resource, so both can be exercised with a mock.
type ChimeSDKVoiceProfileDomainClient interface {
	ListVoiceProfileDomains(ctx context.Context, params *chimesdkvoice.ListVoiceProfileDomainsInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListVoiceProfileDomainsOutput, error)
	DeleteVoiceProfileDomain(ctx context.Context, params *chimesdkvoice.DeleteVoiceProfileDomainInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteVoiceProfileDomainOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKVoiceProfileDomainResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKVoiceProfileDomain{},
		Lister:   &ChimeSDKVoiceProfileDomainLister{},
	})
}

// ChimeSDKVoiceProfileDomainLister lists voice profile domains used for speaker search. Deleting a
// domain also deletes every voice profile stored in it, so voice profiles have no handler of their own.
type ChimeSDKVoiceProfileDomainLister struct {
	mockSvc ChimeSDKVoiceProfileDomainClient
}

func (l *ChimeSDKVoiceProfileDomainLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKVoiceProfileDomainClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkvoice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkvoice.NewListVoiceProfileDomainsPaginator(svc, &chimesdkvoice.ListVoiceProfileDomainsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.VoiceProfileDomains {
			domain := &resp.VoiceProfileDomains[i]
			resources = append(resources, &ChimeSDKVoiceProfileDomain{
				svc:         svc,
				ID:          domain.VoiceProfileDomainId,
				ARN:         domain.VoiceProfileDomainArn,
				Name:        domain.Name,
				Description: domain.Description,
				CreatedAt:   domain.CreatedTimestamp,
			})
		}
	}

	return resources, nil
}

type ChimeSDKVoiceProfileDomain struct {
	svc         ChimeSDKVoiceProfileDomainClient
	ID          *string
	ARN         *string
	Name        *string
	Description *string
	CreatedAt   *time.Time
}

func (r *ChimeSDKVoiceProfileDomain) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVoiceProfileDomain(ctx, &chimesdkvoice.DeleteVoiceProfileDomainInput{
		VoiceProfileDomainId: r.ID,
	})
	return err
}

func (r *ChimeSDKVoiceProfileDomain) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKVoiceProfileDomain) String() string {
	return *r.Name
}
