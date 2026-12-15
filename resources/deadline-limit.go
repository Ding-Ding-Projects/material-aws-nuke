package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DeadlineLimitResource = "DeadlineLimit"

// DeadlineLimitClient is the interface for the deadline operations used by the Deadline Cloud limit lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineLimitClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListLimits(ctx context.Context, params *deadline.ListLimitsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListLimitsOutput, error)
	DeleteLimit(ctx context.Context, params *deadline.DeleteLimitInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteLimitOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineLimitResource,
		Scope:    nuke.Account,
		Resource: &DeadlineLimit{},
		Lister:   &DeadlineLimitLister{},
		DependsOn: []string{
			DeadlineQueueLimitAssociationResource,
		},
	})
}

type DeadlineLimitLister struct {
	mockSvc DeadlineLimitClient
}

func (l *DeadlineLimitLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineLimitClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = deadline.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &deadline.ListFarmsInput{}
	parentPaginator := deadline.NewListFarmsPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.Farms {
			p := &parentPage.Farms[i]
			parents = append(parents, aws.ToString(p.FarmId))
		}
	}

	for _, parent := range parents {
		params := &deadline.ListLimitsInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListLimitsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Limits {
				item := &resp.Limits[i]
				resources = append(resources, &DeadlineLimit{
					svc:                   svc,
					ID:                    item.LimitId,
					FarmID:                item.FarmId,
					Name:                  item.DisplayName,
					AmountRequirementName: item.AmountRequirementName,
					CreatedAt:             item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

// DeadlineLimit represents a Deadline Cloud limit.
type DeadlineLimit struct {
	svc                   DeadlineLimitClient
	ID                    *string
	FarmID                *string
	Name                  *string
	AmountRequirementName *string
	CreatedAt             *time.Time
}

func (r *DeadlineLimit) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLimit(ctx, &deadline.DeleteLimitInput{
		FarmId:  r.FarmID,
		LimitId: r.ID,
	})
	return err
}

func (r *DeadlineLimit) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineLimit) String() string {
	return aws.ToString(r.Name)
}
