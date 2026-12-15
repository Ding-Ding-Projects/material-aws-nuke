package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/synthetics"
	synthetictypes "github.com/aws/aws-sdk-go-v2/service/synthetics/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SyntheticsCanaryResource = "SyntheticsCanary"

// SyntheticsCanaryClient is the subset of the CloudWatch Synthetics API used by the canary lister and resource.
type SyntheticsCanaryClient interface {
	DescribeCanaries(ctx context.Context, params *synthetics.DescribeCanariesInput,
		optFns ...func(*synthetics.Options)) (*synthetics.DescribeCanariesOutput, error)
	StopCanary(ctx context.Context, params *synthetics.StopCanaryInput,
		optFns ...func(*synthetics.Options)) (*synthetics.StopCanaryOutput, error)
	DeleteCanary(ctx context.Context, params *synthetics.DeleteCanaryInput,
		optFns ...func(*synthetics.Options)) (*synthetics.DeleteCanaryOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SyntheticsCanaryResource,
		Scope:    nuke.Account,
		Resource: &SyntheticsCanary{},
		Lister:   &SyntheticsCanaryLister{},
	})
}

type SyntheticsCanaryLister struct {
	mockSvc SyntheticsCanaryClient
}

func (l *SyntheticsCanaryLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc SyntheticsCanaryClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = synthetics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := synthetics.NewDescribeCanariesPaginator(svc, &synthetics.DescribeCanariesInput{
		MaxResults: aws.Int32(20),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Canaries {
			canary := &resp.Canaries[i]
			r := &SyntheticsCanary{
				svc:            svc,
				ID:             canary.Id,
				Name:           canary.Name,
				RuntimeVersion: canary.RuntimeVersion,
				Tags:           canary.Tags,
			}
			if canary.Status != nil {
				r.State = string(canary.Status.State)
			}
			if canary.Timeline != nil {
				r.CreatedAt = canary.Timeline.Created
			}
			resources = append(resources, r)
		}
	}

	return resources, nil
}

type SyntheticsCanary struct {
	svc            SyntheticsCanaryClient
	ID             *string
	Name           *string
	State          string
	RuntimeVersion *string
	CreatedAt      *time.Time
	Tags           map[string]string
}

func (r *SyntheticsCanary) Filter() error {
	if r.State == string(synthetictypes.CanaryStateDeleting) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

// Remove stops the canary if it is running, then deletes it together with the Lambda function and
// layers that Synthetics created for it. A canary that is still stopping cannot be deleted yet; the
// error is returned so that the removal is retried.
func (r *SyntheticsCanary) Remove(ctx context.Context) error {
	if r.State == string(synthetictypes.CanaryStateRunning) || r.State == string(synthetictypes.CanaryStateStarting) {
		if _, err := r.svc.StopCanary(ctx, &synthetics.StopCanaryInput{
			Name: r.Name,
		}); err != nil {
			return err
		}
		r.State = string(synthetictypes.CanaryStateStopping)
	}

	_, err := r.svc.DeleteCanary(ctx, &synthetics.DeleteCanaryInput{
		Name:         r.Name,
		DeleteLambda: true,
	})
	return err
}

func (r *SyntheticsCanary) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SyntheticsCanary) String() string {
	return *r.Name
}
