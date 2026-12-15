package resources

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/directconnect"
	directconnecttypes "github.com/aws/aws-sdk-go-v2/service/directconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DirectConnectLagResource = "DirectConnectLag"

// DirectConnectLagClient is the subset of the Direct Connect API used by the link aggregation group
// lister and resource.
type DirectConnectLagClient interface {
	DescribeLags(ctx context.Context, params *directconnect.DescribeLagsInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DescribeLagsOutput, error)
	DeleteLag(ctx context.Context, params *directconnect.DeleteLagInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DeleteLagOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DirectConnectLagResource,
		Scope:    nuke.Account,
		Resource: &DirectConnectLag{},
		Lister:   &DirectConnectLagLister{},
		// A LAG cannot be deleted while it has active virtual interfaces.
		DependsOn: []string{
			DirectConnectVirtualInterfaceResource,
		},
	})
}

type DirectConnectLagLister struct {
	mockSvc DirectConnectLagClient
}

func (l *DirectConnectLagLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DirectConnectLagClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = directconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &directconnect.DescribeLagsInput{
		MaxResults: aws.Int32(100),
	}

	for {
		resp, err := svc.DescribeLags(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Lags {
			lag := &resp.Lags[i]
			resources = append(resources, &DirectConnectLag{
				svc:                 svc,
				ID:                  lag.LagId,
				Name:                lag.LagName,
				State:               string(lag.LagState),
				Location:            lag.Location,
				ConnectionBandwidth: lag.ConnectionsBandwidth,
				NumberOfConnections: lag.NumberOfConnections,
				Tags:                directConnectTags(lag.Tags),
			})
		}

		if resp.NextToken == nil {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type DirectConnectLag struct {
	svc                 DirectConnectLagClient
	ID                  *string
	Name                *string
	State               string
	Location            *string
	ConnectionBandwidth *string
	NumberOfConnections int32
	Tags                map[string]string
}

func (r *DirectConnectLag) Filter() error {
	switch directconnecttypes.LagState(r.State) {
	case directconnecttypes.LagStateDeleting, directconnecttypes.LagStateDeleted:
		return fmt.Errorf("link aggregation group is %s", r.State)
	default:
		return nil
	}
}

func (r *DirectConnectLag) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLag(ctx, &directconnect.DeleteLagInput{
		LagId: r.ID,
	})
	return err
}

func (r *DirectConnectLag) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DirectConnectLag) String() string {
	return *r.ID
}
