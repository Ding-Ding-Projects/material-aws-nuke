package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DeadlineLicenseEndpointResource = "DeadlineLicenseEndpoint"

// DeadlineLicenseEndpointClient is the interface for the deadline operations used by the Deadline Cloud license
// endpoint lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineLicenseEndpointClient interface {
	ListLicenseEndpoints(ctx context.Context, params *deadline.ListLicenseEndpointsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListLicenseEndpointsOutput, error)
	DeleteLicenseEndpoint(ctx context.Context, params *deadline.DeleteLicenseEndpointInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteLicenseEndpointOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineLicenseEndpointResource,
		Scope:    nuke.Account,
		Resource: &DeadlineLicenseEndpoint{},
		Lister:   &DeadlineLicenseEndpointLister{},
	})
}

type DeadlineLicenseEndpointLister struct {
	mockSvc DeadlineLicenseEndpointClient
}

func (l *DeadlineLicenseEndpointLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineLicenseEndpointClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = deadline.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &deadline.ListLicenseEndpointsInput{}
	paginator := deadline.NewListLicenseEndpointsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.LicenseEndpoints {
			item := &resp.LicenseEndpoints[i]
			resources = append(resources, &DeadlineLicenseEndpoint{
				svc:    svc,
				ID:     item.LicenseEndpointId,
				VpcID:  item.VpcId,
				Status: string(item.Status),
			})
		}
	}

	return resources, nil
}

// DeadlineLicenseEndpoint represents a Deadline Cloud license endpoint.
type DeadlineLicenseEndpoint struct {
	svc    DeadlineLicenseEndpointClient
	ID     *string
	VpcID  *string
	Status string
}

func (r *DeadlineLicenseEndpoint) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLicenseEndpoint(ctx, &deadline.DeleteLicenseEndpointInput{
		LicenseEndpointId: r.ID,
	})
	return err
}

func (r *DeadlineLicenseEndpoint) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineLicenseEndpoint) String() string {
	return aws.ToString(r.ID)
}
