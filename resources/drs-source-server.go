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

const DRSSourceServerResource = "DRSSourceServer"

// DRSSourceServerClient is the interface for the drs operations used by the Elastic Disaster Recovery source
// server lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DRSSourceServerClient interface {
	DescribeSourceServers(ctx context.Context, params *drs.DescribeSourceServersInput,
		optFns ...func(*drs.Options)) (*drs.DescribeSourceServersOutput, error)
	DisconnectSourceServer(ctx context.Context, params *drs.DisconnectSourceServerInput,
		optFns ...func(*drs.Options)) (*drs.DisconnectSourceServerOutput, error)
	DeleteSourceServer(ctx context.Context, params *drs.DeleteSourceServerInput,
		optFns ...func(*drs.Options)) (*drs.DeleteSourceServerOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DRSSourceServerResource,
		Scope:    nuke.Account,
		Resource: &DRSSourceServer{},
		Lister:   &DRSSourceServerLister{},
		DependsOn: []string{
			DRSRecoveryInstanceResource,
			DRSRecoveryPlanResource,
		},
	})
}

type DRSSourceServerLister struct {
	mockSvc DRSSourceServerClient
}

func (l *DRSSourceServerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DRSSourceServerClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = drs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &drs.DescribeSourceServersInput{}
	paginator := drs.NewDescribeSourceServersPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			var ignored *drstypes.UninitializedAccountException
			if errors.As(err, &ignored) {
				return resources, nil
			}
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &DRSSourceServer{
				svc:                svc,
				ID:                 item.SourceServerID,
				ARN:                item.Arn,
				RecoveryInstanceID: item.RecoveryInstanceId,
				SourceNetworkID:    item.SourceNetworkID,
				ReplicationState:   drsSourceServerReplicationState(item.DataReplicationInfo),
				Tags:               item.Tags,
			})
		}
	}

	return resources, nil
}

// DRSSourceServer represents an Elastic Disaster Recovery source server.
type DRSSourceServer struct {
	svc                DRSSourceServerClient
	ID                 *string
	ARN                *string
	RecoveryInstanceID *string
	SourceNetworkID    *string
	ReplicationState   string
	Tags               map[string]string
}

func (r *DRSSourceServer) Remove(ctx context.Context) error {
	// A source server has to be disconnected before it can be deleted. Disconnecting is
	// attempted first; if it fails the delete still runs, and both errors are returned when the
	// delete fails too.
	var disconnectErr error
	if r.ReplicationState != string(drstypes.DataReplicationStateDisconnected) {
		_, disconnectErr = r.svc.DisconnectSourceServer(ctx, &drs.DisconnectSourceServerInput{
			SourceServerID: r.ID,
		})
	}

	_, err := r.svc.DeleteSourceServer(ctx, &drs.DeleteSourceServerInput{
		SourceServerID: r.ID,
	})
	if err != nil {
		return errors.Join(disconnectErr, err)
	}

	return nil
}

func (r *DRSSourceServer) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DRSSourceServer) String() string {
	return aws.ToString(r.ID)
}

func drsSourceServerReplicationState(info *drstypes.DataReplicationInfo) string {
	if info == nil {
		return ""
	}
	return string(info.DataReplicationState)
}
