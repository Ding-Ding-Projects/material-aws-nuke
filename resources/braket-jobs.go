package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/braket"
	brakettypes "github.com/aws/aws-sdk-go-v2/service/braket/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const BraketJobResource = "BraketJob"

// BraketJobClient is the subset of the Braket API used by the hybrid job lister and resource, so
// both can be exercised with a mock.
type BraketJobClient interface {
	SearchJobs(ctx context.Context, params *braket.SearchJobsInput,
		optFns ...func(*braket.Options)) (*braket.SearchJobsOutput, error)
	CancelJob(ctx context.Context, params *braket.CancelJobInput,
		optFns ...func(*braket.Options)) (*braket.CancelJobOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     BraketJobResource,
		Scope:    nuke.Account,
		Resource: &BraketJob{},
		Lister:   &BraketJobLister{},
	})
}

// BraketJobLister lists hybrid jobs that are still queued or running. Hybrid jobs cannot be
// deleted, only canceled, so removing one means canceling it to stop further charges.
type BraketJobLister struct {
	mockSvc BraketJobClient
}

func (l *BraketJobLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc BraketJobClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = braket.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	// SearchJobs requires a filter list but does not support filtering on status, so an empty
	// list is sent and finished jobs are skipped here.
	paginator := braket.NewSearchJobsPaginator(svc, &braket.SearchJobsInput{
		Filters: []brakettypes.SearchJobsFilter{},
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Jobs {
			job := &resp.Jobs[i]
			if braketJobFinished(job.Status) {
				continue
			}

			resources = append(resources, &BraketJob{
				svc:       svc,
				ARN:       job.JobArn,
				Name:      job.JobName,
				Device:    job.Device,
				Status:    string(job.Status),
				CreatedAt: job.CreatedAt,
				StartedAt: job.StartedAt,
				Tags:      job.Tags,
			})
		}
	}

	return resources, nil
}

func braketJobFinished(status brakettypes.JobPrimaryStatus) bool {
	switch status {
	case brakettypes.JobPrimaryStatusCompleted, brakettypes.JobPrimaryStatusFailed,
		brakettypes.JobPrimaryStatusCancelled:
		return true
	}
	return false
}

type BraketJob struct {
	svc       BraketJobClient
	ARN       *string
	Name      *string
	Device    *string
	Status    string
	CreatedAt *time.Time
	StartedAt *time.Time
	Tags      map[string]string
}

func (r *BraketJob) Filter() error {
	status := brakettypes.JobPrimaryStatus(r.Status)
	if status == brakettypes.JobPrimaryStatusCancelling {
		return fmt.Errorf("already canceling")
	}
	if braketJobFinished(status) {
		return fmt.Errorf("finished hybrid jobs cannot be canceled or deleted")
	}
	return nil
}

// Remove cancels the hybrid job. The Braket API has no delete operation for hybrid jobs.
func (r *BraketJob) Remove(ctx context.Context) error {
	_, err := r.svc.CancelJob(ctx, &braket.CancelJobInput{
		JobArn: r.ARN,
	})
	return err
}

func (r *BraketJob) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *BraketJob) String() string {
	return *r.Name
}
