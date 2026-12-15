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

const IVSRealTimePublicKeyResource = "IVSRealTimePublicKey"

// IVSRealTimePublicKeyClient is the subset of the Amazon IVS Real-Time Streaming API used by the public key lister and resource.
type IVSRealTimePublicKeyClient interface {
	ListPublicKeys(ctx context.Context, params *ivsrealtime.ListPublicKeysInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.ListPublicKeysOutput, error)
	DeletePublicKey(ctx context.Context, params *ivsrealtime.DeletePublicKeyInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.DeletePublicKeyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRealTimePublicKeyResource,
		Scope:    nuke.Account,
		Resource: &IVSRealTimePublicKey{},
		Lister:   &IVSRealTimePublicKeyLister{},
	})
}

type IVSRealTimePublicKeyLister struct {
	mockSvc IVSRealTimePublicKeyClient
}

func (l *IVSRealTimePublicKeyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRealTimePublicKeyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivsrealtime.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivsrealtime.NewListPublicKeysPaginator(svc, &ivsrealtime.ListPublicKeysInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.PublicKeys {
			resources = append(resources, &IVSRealTimePublicKey{
				svc:  svc,
				ARN:  item.Arn,
				Name: item.Name,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSRealTimePublicKey struct {
	svc  IVSRealTimePublicKeyClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *IVSRealTimePublicKey) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePublicKey(ctx, &ivsrealtime.DeletePublicKeyInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSRealTimePublicKey) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRealTimePublicKey) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
