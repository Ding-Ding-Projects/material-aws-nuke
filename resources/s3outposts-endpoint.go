package resources

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3outposts"
	s3outpoststypes "github.com/aws/aws-sdk-go-v2/service/s3outposts/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const S3OutpostsEndpointResource = "S3OutpostsEndpoint"

// S3OutpostsEndpointClient is the subset of the S3 on Outposts API used by the endpoint lister and
// resource.
type S3OutpostsEndpointClient interface {
	ListEndpoints(ctx context.Context, params *s3outposts.ListEndpointsInput,
		optFns ...func(*s3outposts.Options)) (*s3outposts.ListEndpointsOutput, error)
	DeleteEndpoint(ctx context.Context, params *s3outposts.DeleteEndpointInput,
		optFns ...func(*s3outposts.Options)) (*s3outposts.DeleteEndpointOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     S3OutpostsEndpointResource,
		Scope:    nuke.Account,
		Resource: &S3OutpostsEndpoint{},
		Lister:   &S3OutpostsEndpointLister{},
	})
}

type S3OutpostsEndpointLister struct {
	mockSvc S3OutpostsEndpointClient
}

// List returns the endpoints this account created. Endpoints shared with the account through AWS RAM
// are served by ListSharedEndpoints and are not included.
func (l *S3OutpostsEndpointLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc S3OutpostsEndpointClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = s3outposts.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := s3outposts.NewListEndpointsPaginator(svc, &s3outposts.ListEndpointsInput{
		MaxResults: 100,
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Endpoints {
			endpoint := &resp.Endpoints[i]
			resources = append(resources, &S3OutpostsEndpoint{
				svc:          svc,
				ID:           s3OutpostsEndpointID(endpoint.EndpointArn),
				ARN:          endpoint.EndpointArn,
				OutpostID:    endpoint.OutpostsId,
				Status:       string(endpoint.Status),
				AccessType:   string(endpoint.AccessType),
				CidrBlock:    endpoint.CidrBlock,
				VpcID:        endpoint.VpcId,
				SubnetID:     endpoint.SubnetId,
				CreationTime: endpoint.CreationTime,
			})
		}
	}

	return resources, nil
}

// s3OutpostsEndpointID extracts the endpoint ID from an endpoint ARN of the form
// arn:aws:s3-outposts:<region>:<account>:outpost/<outpost-id>/endpoint/<endpoint-id>.
func s3OutpostsEndpointID(arn *string) *string {
	if arn == nil {
		return nil
	}

	const marker = "/endpoint/"
	idx := strings.LastIndex(*arn, marker)
	if idx < 0 {
		return nil
	}

	return aws.String((*arn)[idx+len(marker):])
}

type S3OutpostsEndpoint struct {
	svc          S3OutpostsEndpointClient
	ID           *string
	ARN          *string
	OutpostID    *string
	Status       string
	AccessType   string
	CidrBlock    *string
	VpcID        *string
	SubnetID     *string
	CreationTime *time.Time
}

func (r *S3OutpostsEndpoint) Filter() error {
	if r.Status == string(s3outpoststypes.EndpointStatusDeleting) {
		return errors.New("endpoint is already being deleted")
	}
	if r.ID == nil {
		return errors.New("endpoint ID could not be read from the endpoint ARN")
	}
	return nil
}

func (r *S3OutpostsEndpoint) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEndpoint(ctx, &s3outposts.DeleteEndpointInput{
		EndpointId: r.ID,
		OutpostId:  r.OutpostID,
	})
	return err
}

func (r *S3OutpostsEndpoint) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *S3OutpostsEndpoint) String() string {
	return *r.ARN
}
