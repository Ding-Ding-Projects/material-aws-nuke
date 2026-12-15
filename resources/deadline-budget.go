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

const DeadlineBudgetResource = "DeadlineBudget"

// DeadlineBudgetClient is the interface for the deadline operations used by the Deadline Cloud budget lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineBudgetClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListBudgets(ctx context.Context, params *deadline.ListBudgetsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListBudgetsOutput, error)
	DeleteBudget(ctx context.Context, params *deadline.DeleteBudgetInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteBudgetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineBudgetResource,
		Scope:    nuke.Account,
		Resource: &DeadlineBudget{},
		Lister:   &DeadlineBudgetLister{},
	})
}

type DeadlineBudgetLister struct {
	mockSvc DeadlineBudgetClient
}

func (l *DeadlineBudgetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineBudgetClient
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
		params := &deadline.ListBudgetsInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListBudgetsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Budgets {
				item := &resp.Budgets[i]
				resources = append(resources, &DeadlineBudget{
					svc:       svc,
					ID:        item.BudgetId,
					FarmID:    aws.String(parent),
					Name:      item.DisplayName,
					Status:    string(item.Status),
					CreatedAt: item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

// DeadlineBudget represents a Deadline Cloud budget.
type DeadlineBudget struct {
	svc       DeadlineBudgetClient
	ID        *string
	FarmID    *string
	Name      *string
	Status    string
	CreatedAt *time.Time
}

func (r *DeadlineBudget) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteBudget(ctx, &deadline.DeleteBudgetInput{
		BudgetId: r.ID,
		FarmId:   r.FarmID,
	})
	return err
}

func (r *DeadlineBudget) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineBudget) String() string {
	return aws.ToString(r.Name)
}
