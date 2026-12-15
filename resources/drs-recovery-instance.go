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

const DRSRecoveryInstanceResource = "DRSRecoveryInstance"

// DRSRecoveryInstanceClient is the interface for the drs operations used by the Elastic Disaster Recovery
// recovery instance lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DRSRecoveryInstanceClient interface {
	DescribeRecoveryInstances(ctx context.Context, params *drs.DescribeRecoveryInstancesInput,
		optFns ...func(*drs.Options)) (*drs.DescribeRecoveryInstancesOutput, error)
	DisconnectRecoveryInstance(ctx context.Context, params *drs.DisconnectRecoveryInstanceInput,
		optFns ...func(*drs.Options)) (*drs.DisconnectRecoveryInstanceOutput, error)
	DeleteRecoveryInstance(ctx context.Context, params *drs.DeleteRecoveryInstanceInput,
		optFns ...func(*drs.Options)) (*drs.DeleteRecoveryInstanceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DRSRecoveryInstanceResource,
		Scope:    nuke.Account,
		Resource: &DRSRecoveryInstance{},
		Lister:   &DRSRecoveryInstanceLister{},
	})
}

type DRSRecoveryInstanceLister struct {
	mockSvc DRSRecoveryInstanceClient
}

func (l *DRSRecoveryInstanceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DRSRecoveryInstanceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = drs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &drs.DescribeRecoveryInstancesInput{}
	paginator := drs.NewDescribeRecoveryInstancesPaginator(svc, params)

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
			resources = append(resources, &DRSRecoveryInstance{
				svc:              svc,
				ID:               item.RecoveryInstanceID,
				ARN:              item.Arn,
				SourceServerID:   item.SourceServerID,
				EC2InstanceID:    item.Ec2InstanceID,
				IsDrill:          item.IsDrill,
				ReplicationState: drsRecoveryInstanceReplicationState(item.DataReplicationInfo),
				Tags:             item.Tags,
			})
		}
	}

	return resources, nil
}

// DRSRecoveryInstance represents an Elastic Disaster Recovery recovery instance.
type DRSRecoveryInstance struct {
	svc              DRSRecoveryInstanceClient
	ID               *string
	ARN              *string
	SourceServerID   *string
	EC2InstanceID    *string
	IsDrill          *bool
	ReplicationState string
	Tags             map[string]string
}

func (r *DRSRecoveryInstance) Remove(ctx context.Context) error {
	// A recovery instance has to be disconnected before it can be deleted. Disconnecting is
	// attempted first; if it fails the delete still runs, and both errors are returned when the
	// delete fails too.
	var disconnectErr error
	if r.ReplicationState != string(drstypes.RecoveryInstanceDataReplicationStateDisconnected) {
		_, disconnectErr = r.svc.DisconnectRecoveryInstance(ctx, &drs.DisconnectRecoveryInstanceInput{
			RecoveryInstanceID: r.ID,
		})
	}

	_, err := r.svc.DeleteRecoveryInstance(ctx, &drs.DeleteRecoveryInstanceInput{
		RecoveryInstanceID: r.ID,
	})
	if err != nil {
		return errors.Join(disconnectErr, err)
	}

	return nil
}

func (r *DRSRecoveryInstance) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DRSRecoveryInstance) String() string {
	return aws.ToString(r.ID)
}

func drsRecoveryInstanceReplicationState(info *drstypes.RecoveryInstanceDataReplicationInfo) string {
	if info == nil {
		return ""
	}
	return string(info.DataReplicationState)
}
