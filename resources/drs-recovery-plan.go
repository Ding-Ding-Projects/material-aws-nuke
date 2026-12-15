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

const DRSRecoveryPlanResource = "DRSRecoveryPlan"

// DRSRecoveryPlanClient is the interface for the drs operations used by the Elastic Disaster Recovery recovery
// plan lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DRSRecoveryPlanClient interface {
	ListRecoveryPlans(ctx context.Context, params *drs.ListRecoveryPlansInput,
		optFns ...func(*drs.Options)) (*drs.ListRecoveryPlansOutput, error)
	ListTagsForResource(ctx context.Context, params *drs.ListTagsForResourceInput,
		optFns ...func(*drs.Options)) (*drs.ListTagsForResourceOutput, error)
	DeleteRecoveryPlan(ctx context.Context, params *drs.DeleteRecoveryPlanInput,
		optFns ...func(*drs.Options)) (*drs.DeleteRecoveryPlanOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DRSRecoveryPlanResource,
		Scope:    nuke.Account,
		Resource: &DRSRecoveryPlan{},
		Lister:   &DRSRecoveryPlanLister{},
	})
}

type DRSRecoveryPlanLister struct {
	mockSvc DRSRecoveryPlanClient
}

func (l *DRSRecoveryPlanLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DRSRecoveryPlanClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = drs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &drs.ListRecoveryPlansInput{}
	paginator := drs.NewListRecoveryPlansPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			var ignored *drstypes.UninitializedAccountException
			if errors.As(err, &ignored) {
				return resources, nil
			}
			return nil, err
		}

		for i := range resp.RecoveryPlans {
			item := &resp.RecoveryPlans[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &drs.ListTagsForResourceInput{
				ResourceArn: item.RecoveryPlanArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Elastic Disaster Recovery recovery plan: %s",
					aws.ToString(item.RecoveryPlanArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &DRSRecoveryPlan{
				svc:       svc,
				ARN:       item.RecoveryPlanArn,
				Name:      item.Name,
				Status:    string(item.Status),
				CreatedAt: item.CreatedAt,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// DRSRecoveryPlan represents an Elastic Disaster Recovery recovery plan.
type DRSRecoveryPlan struct {
	svc       DRSRecoveryPlanClient
	ARN       *string
	Name      *string
	Status    string
	CreatedAt *string
	Tags      map[string]string
}

func (r *DRSRecoveryPlan) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRecoveryPlan(ctx, &drs.DeleteRecoveryPlanInput{
		RecoveryPlanArn: r.ARN,
	})
	return err
}

func (r *DRSRecoveryPlan) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DRSRecoveryPlan) String() string {
	return aws.ToString(r.Name)
}
