package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivs"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSPlaybackRestrictionPolicyResource = "IVSPlaybackRestrictionPolicy"

// IVSPlaybackRestrictionPolicyClient is the subset of the Amazon IVS API used by the playback restriction policy lister and resource.
type IVSPlaybackRestrictionPolicyClient interface {
	ListPlaybackRestrictionPolicies(ctx context.Context, params *ivs.ListPlaybackRestrictionPoliciesInput,
		optFns ...func(*ivs.Options)) (*ivs.ListPlaybackRestrictionPoliciesOutput, error)
	DeletePlaybackRestrictionPolicy(ctx context.Context, params *ivs.DeletePlaybackRestrictionPolicyInput,
		optFns ...func(*ivs.Options)) (*ivs.DeletePlaybackRestrictionPolicyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSPlaybackRestrictionPolicyResource,
		Scope:    nuke.Account,
		Resource: &IVSPlaybackRestrictionPolicy{},
		Lister:   &IVSPlaybackRestrictionPolicyLister{},
		// Channels reference playback restriction policies, so remove channels first.
		DependsOn: []string{
			IVSChannelResource,
		},
	})
}

type IVSPlaybackRestrictionPolicyLister struct {
	mockSvc IVSPlaybackRestrictionPolicyClient
}

func (l *IVSPlaybackRestrictionPolicyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSPlaybackRestrictionPolicyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivs.NewListPlaybackRestrictionPoliciesPaginator(svc, &ivs.ListPlaybackRestrictionPoliciesInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.PlaybackRestrictionPolicies {
			resources = append(resources, &IVSPlaybackRestrictionPolicy{
				svc:  svc,
				ARN:  item.Arn,
				Name: item.Name,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSPlaybackRestrictionPolicy struct {
	svc  IVSPlaybackRestrictionPolicyClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *IVSPlaybackRestrictionPolicy) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePlaybackRestrictionPolicy(ctx, &ivs.DeletePlaybackRestrictionPolicyInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSPlaybackRestrictionPolicy) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSPlaybackRestrictionPolicy) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
