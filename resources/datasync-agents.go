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

const DataSyncAgentResource = "DataSyncAgent"

// DataSyncAgentClient is the subset of the DataSync API used by the agent lister and resource.
type DataSyncAgentClient interface {
	ListAgents(ctx context.Context, params *datasync.ListAgentsInput,
		optFns ...func(*datasync.Options)) (*datasync.ListAgentsOutput, error)
	DeleteAgent(ctx context.Context, params *datasync.DeleteAgentInput,
		optFns ...func(*datasync.Options)) (*datasync.DeleteAgentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataSyncAgentResource,
		Scope:    nuke.Account,
		Resource: &DataSyncAgent{},
		Lister:   &DataSyncAgentLister{},
		// Locations for on-premises and other-cloud storage reference the agents that reach them.
		DependsOn: []string{
			DataSyncLocationResource,
		},
	})
}

type DataSyncAgentLister struct {
	mockSvc DataSyncAgentClient
}

func (l *DataSyncAgentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataSyncAgentClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = datasync.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := datasync.NewListAgentsPaginator(svc, &datasync.ListAgentsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, agent := range resp.Agents {
			r := &DataSyncAgent{
				svc:    svc,
				ARN:    agent.AgentArn,
				Name:   agent.Name,
				Status: string(agent.Status),
			}
			if agent.Platform != nil {
				r.Version = agent.Platform.Version
			}
			resources = append(resources, r)
		}
	}

	return resources, nil
}

type DataSyncAgent struct {
	svc     DataSyncAgentClient
	ARN     *string
	Name    *string
	Status  string
	Version *string
}

// Remove deletes the agent resource from the account. The agent virtual machine or EC2 instance
// itself is not affected.
func (r *DataSyncAgent) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAgent(ctx, &datasync.DeleteAgentInput{
		AgentArn: r.ARN,
	})
	return err
}

func (r *DataSyncAgent) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataSyncAgent) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
