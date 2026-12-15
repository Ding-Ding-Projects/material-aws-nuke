package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/braket"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const BraketSpendingLimitResource = "BraketSpendingLimit"

// BraketSpendingLimitClient is the subset of the Braket API used by the spending limit lister and
// resource, so both can be exercised with a mock.
type BraketSpendingLimitClient interface {
	SearchSpendingLimits(ctx context.Context, params *braket.SearchSpendingLimitsInput,
		optFns ...func(*braket.Options)) (*braket.SearchSpendingLimitsOutput, error)
	DeleteSpendingLimit(ctx context.Context, params *braket.DeleteSpendingLimitInput,
		optFns ...func(*braket.Options)) (*braket.DeleteSpendingLimitOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     BraketSpendingLimitResource,
		Scope:    nuke.Account,
		Resource: &BraketSpendingLimit{},
		Lister:   &BraketSpendingLimitLister{},
	})
}

type BraketSpendingLimitLister struct {
	mockSvc BraketSpendingLimitClient
}

func (l *BraketSpendingLimitLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc BraketSpendingLimitClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = braket.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := braket.NewSearchSpendingLimitsPaginator(svc, &braket.SearchSpendingLimitsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SpendingLimits {
			limit := &resp.SpendingLimits[i]
			resources = append(resources, &BraketSpendingLimit{
				svc:           svc,
				ARN:           limit.SpendingLimitArn,
				DeviceArn:     limit.DeviceArn,
				SpendingLimit: limit.SpendingLimit,
				CreatedAt:     limit.CreatedAt,
				Tags:          limit.Tags,
			})
		}
	}

	return resources, nil
}

type BraketSpendingLimit struct {
	svc           BraketSpendingLimitClient
	ARN           *string
	DeviceArn     *string
	SpendingLimit *string
	CreatedAt     *time.Time
	Tags          map[string]string
}

func (r *BraketSpendingLimit) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSpendingLimit(ctx, &braket.DeleteSpendingLimitInput{
		SpendingLimitArn: r.ARN,
	})
	return err
}

func (r *BraketSpendingLimit) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *BraketSpendingLimit) String() string {
	return *r.ARN
}
