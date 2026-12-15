package resources

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securitylake"
	securitylaketypes "github.com/aws/aws-sdk-go-v2/service/securitylake/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SecurityLakeDataLakeResource = "SecurityLakeDataLake"

// SecurityLakeClient is the subset of the Amazon Security Lake API used by the data lake, subscriber
// and custom log source handlers.
type SecurityLakeClient interface {
	ListDataLakes(ctx context.Context, params *securitylake.ListDataLakesInput,
		optFns ...func(*securitylake.Options)) (*securitylake.ListDataLakesOutput, error)
	DeleteDataLake(ctx context.Context, params *securitylake.DeleteDataLakeInput,
		optFns ...func(*securitylake.Options)) (*securitylake.DeleteDataLakeOutput, error)
	ListSubscribers(ctx context.Context, params *securitylake.ListSubscribersInput,
		optFns ...func(*securitylake.Options)) (*securitylake.ListSubscribersOutput, error)
	DeleteSubscriber(ctx context.Context, params *securitylake.DeleteSubscriberInput,
		optFns ...func(*securitylake.Options)) (*securitylake.DeleteSubscriberOutput, error)
	ListLogSources(ctx context.Context, params *securitylake.ListLogSourcesInput,
		optFns ...func(*securitylake.Options)) (*securitylake.ListLogSourcesOutput, error)
	DeleteCustomLogSource(ctx context.Context, params *securitylake.DeleteCustomLogSourceInput,
		optFns ...func(*securitylake.Options)) (*securitylake.DeleteCustomLogSourceOutput, error)
}

// newSecurityLakeClient returns the mock when one is set, otherwise a real client.
func newSecurityLakeClient(mockSvc SecurityLakeClient, opts *nuke.ListerOpts) SecurityLakeClient {
	if mockSvc != nil {
		return mockSvc
	}
	return securitylake.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SecurityLakeDataLakeResource,
		Scope:    nuke.Account,
		Resource: &SecurityLakeDataLake{},
		Lister:   &SecurityLakeDataLakeLister{},
		DependsOn: []string{
			SecurityLakeSubscriberResource,
			SecurityLakeCustomLogSourceResource,
		},
	})
}

type SecurityLakeDataLakeLister struct {
	mockSvc SecurityLakeClient
}

// List returns the data lake configured in the scanned Region, if there is one. Security Lake keeps
// one data lake per Region, so each Region's data lake is listed and removed by its own scan.
func (l *SecurityLakeDataLakeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSecurityLakeClient(l.mockSvc, opts)

	var resources []resource.Resource

	resp, err := svc.ListDataLakes(ctx, &securitylake.ListDataLakesInput{
		Regions: []string{opts.Region.Name},
	})
	if err != nil {
		var notFound *securitylaketypes.ResourceNotFoundException
		if errors.As(err, &notFound) {
			return resources, nil
		}
		return nil, err
	}

	for i := range resp.DataLakes {
		lake := &resp.DataLakes[i]
		region := lake.Region
		if region == nil {
			region = aws.String(opts.Region.Name)
		}

		resources = append(resources, &SecurityLakeDataLake{
			svc:          svc,
			ARN:          lake.DataLakeArn,
			Region:       region,
			CreateStatus: string(lake.CreateStatus),
			S3BucketARN:  lake.S3BucketArn,
		})
	}

	return resources, nil
}

type SecurityLakeDataLake struct {
	svc          SecurityLakeClient
	ARN          *string
	Region       *string
	CreateStatus string
	S3BucketARN  *string
}

// Remove disables Security Lake in the data lake's Region. The S3 bucket that holds the collected
// data is retained by the service and is handled by the S3 bucket resource.
func (r *SecurityLakeDataLake) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataLake(ctx, &securitylake.DeleteDataLakeInput{
		Regions: []string{*r.Region},
	})
	return err
}

func (r *SecurityLakeDataLake) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SecurityLakeDataLake) String() string {
	if r.ARN != nil {
		return *r.ARN
	}
	return *r.Region
}
