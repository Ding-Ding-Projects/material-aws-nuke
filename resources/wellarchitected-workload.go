package resources

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WellArchitectedWorkloadResource = "WellArchitectedWorkload"

// WellArchitectedClient is the subset of the AWS Well-Architected Tool API used by the workload,
// lens, review template, profile and agent profile handlers.
type WellArchitectedClient interface {
	ListWorkloads(ctx context.Context, params *wellarchitected.ListWorkloadsInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.ListWorkloadsOutput, error)
	DeleteWorkload(ctx context.Context, params *wellarchitected.DeleteWorkloadInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.DeleteWorkloadOutput, error)
	ListLenses(ctx context.Context, params *wellarchitected.ListLensesInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.ListLensesOutput, error)
	DeleteLens(ctx context.Context, params *wellarchitected.DeleteLensInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.DeleteLensOutput, error)
	ListReviewTemplates(ctx context.Context, params *wellarchitected.ListReviewTemplatesInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.ListReviewTemplatesOutput, error)
	DeleteReviewTemplate(ctx context.Context, params *wellarchitected.DeleteReviewTemplateInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.DeleteReviewTemplateOutput, error)
	ListProfiles(ctx context.Context, params *wellarchitected.ListProfilesInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.ListProfilesOutput, error)
	DeleteProfile(ctx context.Context, params *wellarchitected.DeleteProfileInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.DeleteProfileOutput, error)
	ListAgentProfiles(ctx context.Context, params *wellarchitected.ListAgentProfilesInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.ListAgentProfilesOutput, error)
	UpdateAgentProfile(ctx context.Context, params *wellarchitected.UpdateAgentProfileInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.UpdateAgentProfileOutput, error)
	DeleteAgentProfile(ctx context.Context, params *wellarchitected.DeleteAgentProfileInput,
		optFns ...func(*wellarchitected.Options)) (*wellarchitected.DeleteAgentProfileOutput, error)
}

// newWellArchitectedClient returns the mock when one is set, otherwise a real client.
func newWellArchitectedClient(mockSvc WellArchitectedClient, opts *nuke.ListerOpts) WellArchitectedClient {
	if mockSvc != nil {
		return mockSvc
	}
	return wellarchitected.NewFromConfig(*opts.Config)
}

// wellArchitectedOwnerFilter rejects items that another account shared with this one.
func wellArchitectedOwnerFilter(owner, accountID *string) error {
	if owner != nil && accountID != nil && *owner != "" && *owner != *accountID {
		return errors.New("owned by another account")
	}
	return nil
}

func init() {
	registry.Register(&registry.Registration{
		Name:     WellArchitectedWorkloadResource,
		Scope:    nuke.Account,
		Resource: &WellArchitectedWorkload{},
		Lister:   &WellArchitectedWorkloadLister{},
	})
}

type WellArchitectedWorkloadLister struct {
	mockSvc WellArchitectedClient
}

// List returns the workloads visible to the account. Milestones, lens reviews and answers belong to
// a workload and are deleted together with it.
func (l *WellArchitectedWorkloadLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWellArchitectedClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := wellarchitected.NewListWorkloadsPaginator(svc, &wellarchitected.ListWorkloadsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.WorkloadSummaries {
			workload := &resp.WorkloadSummaries[i]
			resources = append(resources, &WellArchitectedWorkload{
				svc:               svc,
				accountID:         opts.AccountID,
				ID:                workload.WorkloadId,
				ARN:               workload.WorkloadArn,
				Name:              workload.WorkloadName,
				Owner:             workload.Owner,
				ImprovementStatus: string(workload.ImprovementStatus),
				UpdatedAt:         workload.UpdatedAt,
			})
		}
	}

	return resources, nil
}

type WellArchitectedWorkload struct {
	svc               WellArchitectedClient
	accountID         *string
	ID                *string
	ARN               *string
	Name              *string
	Owner             *string
	ImprovementStatus string
	UpdatedAt         *time.Time
}

func (r *WellArchitectedWorkload) Filter() error {
	return wellArchitectedOwnerFilter(r.Owner, r.accountID)
}

func (r *WellArchitectedWorkload) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWorkload(ctx, &wellarchitected.DeleteWorkloadInput{
		WorkloadId: r.ID,
	})
	return err
}

func (r *WellArchitectedWorkload) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WellArchitectedWorkload) String() string {
	return *r.Name
}
