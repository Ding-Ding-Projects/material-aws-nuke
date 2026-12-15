package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssmincidents"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SSMIncidentsResponsePlanResource = "SSMIncidentsResponsePlan"

// SSMIncidentsClient is the subset of the Incident Manager API used by the response plan and
// replication set handlers.
type SSMIncidentsClient interface {
	ListResponsePlans(ctx context.Context, params *ssmincidents.ListResponsePlansInput,
		optFns ...func(*ssmincidents.Options)) (*ssmincidents.ListResponsePlansOutput, error)
	DeleteResponsePlan(ctx context.Context, params *ssmincidents.DeleteResponsePlanInput,
		optFns ...func(*ssmincidents.Options)) (*ssmincidents.DeleteResponsePlanOutput, error)
	ListReplicationSets(ctx context.Context, params *ssmincidents.ListReplicationSetsInput,
		optFns ...func(*ssmincidents.Options)) (*ssmincidents.ListReplicationSetsOutput, error)
	GetReplicationSet(ctx context.Context, params *ssmincidents.GetReplicationSetInput,
		optFns ...func(*ssmincidents.Options)) (*ssmincidents.GetReplicationSetOutput, error)
	UpdateDeletionProtection(ctx context.Context, params *ssmincidents.UpdateDeletionProtectionInput,
		optFns ...func(*ssmincidents.Options)) (*ssmincidents.UpdateDeletionProtectionOutput, error)
	DeleteReplicationSet(ctx context.Context, params *ssmincidents.DeleteReplicationSetInput,
		optFns ...func(*ssmincidents.Options)) (*ssmincidents.DeleteReplicationSetOutput, error)
}

// newSSMIncidentsClient returns the mock when one is set, otherwise a real client.
func newSSMIncidentsClient(mockSvc SSMIncidentsClient, opts *nuke.ListerOpts) SSMIncidentsClient {
	if mockSvc != nil {
		return mockSvc
	}
	return ssmincidents.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SSMIncidentsResponsePlanResource,
		Scope:    nuke.Account,
		Resource: &SSMIncidentsResponsePlan{},
		Lister:   &SSMIncidentsResponsePlanLister{},
	})
}

type SSMIncidentsResponsePlanLister struct {
	mockSvc SSMIncidentsClient
}

func (l *SSMIncidentsResponsePlanLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSSMIncidentsClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := ssmincidents.NewListResponsePlansPaginator(svc, &ssmincidents.ListResponsePlansInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ResponsePlanSummaries {
			plan := &resp.ResponsePlanSummaries[i]
			resources = append(resources, &SSMIncidentsResponsePlan{
				svc:         svc,
				ARN:         plan.Arn,
				Name:        plan.Name,
				DisplayName: plan.DisplayName,
			})
		}
	}

	return resources, nil
}

type SSMIncidentsResponsePlan struct {
	svc         SSMIncidentsClient
	ARN         *string
	Name        *string
	DisplayName *string
}

func (r *SSMIncidentsResponsePlan) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResponsePlan(ctx, &ssmincidents.DeleteResponsePlanInput{
		Arn: r.ARN,
	})
	return err
}

func (r *SSMIncidentsResponsePlan) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SSMIncidentsResponsePlan) String() string {
	return *r.Name
}
