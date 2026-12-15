package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/datasync"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DataSyncTaskResource = "DataSyncTask"

// DataSyncTaskClient is the subset of the DataSync API used by the task lister and resource.
type DataSyncTaskClient interface {
	ListTasks(ctx context.Context, params *datasync.ListTasksInput,
		optFns ...func(*datasync.Options)) (*datasync.ListTasksOutput, error)
	DeleteTask(ctx context.Context, params *datasync.DeleteTaskInput,
		optFns ...func(*datasync.Options)) (*datasync.DeleteTaskOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataSyncTaskResource,
		Scope:    nuke.Account,
		Resource: &DataSyncTask{},
		Lister:   &DataSyncTaskLister{},
	})
}

type DataSyncTaskLister struct {
	mockSvc DataSyncTaskClient
}

func (l *DataSyncTaskLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataSyncTaskClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = datasync.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := datasync.NewListTasksPaginator(svc, &datasync.ListTasksInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, task := range resp.Tasks {
			resources = append(resources, &DataSyncTask{
				svc:      svc,
				ARN:      task.TaskArn,
				Name:     task.Name,
				Status:   string(task.Status),
				TaskMode: string(task.TaskMode),
			})
		}
	}

	return resources, nil
}

type DataSyncTask struct {
	svc      DataSyncTaskClient
	ARN      *string
	Name     *string
	Status   string
	TaskMode string
}

func (r *DataSyncTask) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTask(ctx, &datasync.DeleteTaskInput{
		TaskArn: r.ARN,
	})
	return err
}

func (r *DataSyncTask) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataSyncTask) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
