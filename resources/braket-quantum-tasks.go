package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/braket"
	brakettypes "github.com/aws/aws-sdk-go-v2/service/braket/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const BraketQuantumTaskResource = "BraketQuantumTask"

// braketActiveQuantumTaskStatuses are the quantum task states that can still be canceled.
// Finished tasks cannot be deleted through the Braket API; they are kept in the task history.
var braketActiveQuantumTaskStatuses = []brakettypes.QuantumTaskStatus{
	brakettypes.QuantumTaskStatusCreated,
	brakettypes.QuantumTaskStatusQueued,
	brakettypes.QuantumTaskStatusRunning,
}

// BraketQuantumTaskClient is the subset of the Braket API used by the quantum task lister and
// resource, so both can be exercised with a mock.
type BraketQuantumTaskClient interface {
	SearchQuantumTasks(ctx context.Context, params *braket.SearchQuantumTasksInput,
		optFns ...func(*braket.Options)) (*braket.SearchQuantumTasksOutput, error)
	CancelQuantumTask(ctx context.Context, params *braket.CancelQuantumTaskInput,
		optFns ...func(*braket.Options)) (*braket.CancelQuantumTaskOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     BraketQuantumTaskResource,
		Scope:    nuke.Account,
		Resource: &BraketQuantumTask{},
		Lister:   &BraketQuantumTaskLister{},
	})
}

// BraketQuantumTaskLister lists quantum tasks that are still waiting or running. Quantum tasks
// cannot be deleted, only canceled, so removing one means canceling it to stop further charges.
type BraketQuantumTaskLister struct {
	mockSvc BraketQuantumTaskClient
}

func (l *BraketQuantumTaskLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc BraketQuantumTaskClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = braket.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	for _, status := range braketActiveQuantumTaskStatuses {
		paginator := braket.NewSearchQuantumTasksPaginator(svc, &braket.SearchQuantumTasksInput{
			Filters: []brakettypes.SearchQuantumTasksFilter{
				{
					Name:     aws.String("status"),
					Operator: brakettypes.SearchQuantumTasksFilterOperatorEqual,
					Values:   []string{string(status)},
				},
			},
		})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.QuantumTasks {
				task := &resp.QuantumTasks[i]
				resources = append(resources, &BraketQuantumTask{
					svc:       svc,
					ARN:       task.QuantumTaskArn,
					DeviceArn: task.DeviceArn,
					Status:    string(task.Status),
					Shots:     task.Shots,
					CreatedAt: task.CreatedAt,
					Tags:      task.Tags,
				})
			}
		}
	}

	return resources, nil
}

type BraketQuantumTask struct {
	svc       BraketQuantumTaskClient
	ARN       *string
	DeviceArn *string
	Status    string
	Shots     *int64
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *BraketQuantumTask) Filter() error {
	switch brakettypes.QuantumTaskStatus(r.Status) {
	case brakettypes.QuantumTaskStatusCancelling:
		return fmt.Errorf("already canceling")
	case brakettypes.QuantumTaskStatusCompleted, brakettypes.QuantumTaskStatusFailed,
		brakettypes.QuantumTaskStatusCancelled:
		return fmt.Errorf("finished quantum tasks cannot be canceled or deleted")
	}
	return nil
}

// Remove cancels the quantum task. The Braket API has no delete operation for quantum tasks.
func (r *BraketQuantumTask) Remove(ctx context.Context) error {
	_, err := r.svc.CancelQuantumTask(ctx, &braket.CancelQuantumTaskInput{
		QuantumTaskArn: r.ARN,
	})
	return err
}

func (r *BraketQuantumTask) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *BraketQuantumTask) String() string {
	return *r.ARN
}
