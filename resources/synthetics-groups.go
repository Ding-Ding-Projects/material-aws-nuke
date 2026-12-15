package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/synthetics"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SyntheticsGroupResource = "SyntheticsGroup"

// SyntheticsGroupClient is the subset of the CloudWatch Synthetics API used by the group lister and resource.
type SyntheticsGroupClient interface {
	ListGroups(ctx context.Context, params *synthetics.ListGroupsInput,
		optFns ...func(*synthetics.Options)) (*synthetics.ListGroupsOutput, error)
	DeleteGroup(ctx context.Context, params *synthetics.DeleteGroupInput,
		optFns ...func(*synthetics.Options)) (*synthetics.DeleteGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SyntheticsGroupResource,
		Scope:    nuke.Account,
		Resource: &SyntheticsGroup{},
		Lister:   &SyntheticsGroupLister{},
	})
}

type SyntheticsGroupLister struct {
	mockSvc SyntheticsGroupClient
}

func (l *SyntheticsGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc SyntheticsGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = synthetics.NewFromConfig(*opts.Config)
	}

	var region string
	if opts.Region != nil {
		region = opts.Region.Name
	}

	var resources []resource.Resource

	paginator := synthetics.NewListGroupsPaginator(svc, &synthetics.ListGroupsInput{
		MaxResults: aws.Int32(20),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, group := range resp.Groups {
			resources = append(resources, &SyntheticsGroup{
				svc:           svc,
				ID:            group.Id,
				Name:          group.Name,
				ARN:           group.Arn,
				HomeRegion:    syntheticsGroupHomeRegion(group.Arn),
				currentRegion: region,
			})
		}
	}

	return resources, nil
}

type SyntheticsGroup struct {
	svc           SyntheticsGroupClient
	ID            *string
	Name          *string
	ARN           *string
	HomeRegion    string
	currentRegion string
}

// syntheticsGroupHomeRegion returns the region embedded in a group ARN. Groups are visible in every
// region, but can only be deleted from the region they were created in.
func syntheticsGroupHomeRegion(arn *string) string {
	if arn == nil {
		return ""
	}
	parts := strings.Split(*arn, ":")
	if len(parts) < 4 {
		return ""
	}
	return parts[3]
}

// Filter skips groups whose home region is not the region being processed, so each group is
// removed exactly once, from the only region that accepts the delete request.
func (r *SyntheticsGroup) Filter() error {
	if r.HomeRegion != "" && r.currentRegion != "" && r.HomeRegion != r.currentRegion {
		return fmt.Errorf("group belongs to region %s", r.HomeRegion)
	}
	return nil
}

func (r *SyntheticsGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteGroup(ctx, &synthetics.DeleteGroupInput{
		GroupIdentifier: r.ID,
	})
	return err
}

func (r *SyntheticsGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SyntheticsGroup) String() string {
	return *r.Name
}
