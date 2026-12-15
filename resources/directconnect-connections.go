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

const DirectConnectConnectionResource = "DirectConnectConnection"

// DirectConnectConnectionClient is the subset of the Direct Connect API used by the connection
// lister and resource.
type DirectConnectConnectionClient interface {
	DescribeConnections(ctx context.Context, params *directconnect.DescribeConnectionsInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DescribeConnectionsOutput, error)
	DeleteConnection(ctx context.Context, params *directconnect.DeleteConnectionInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DeleteConnectionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DirectConnectConnectionResource,
		Scope:    nuke.Account,
		Resource: &DirectConnectConnection{},
		Lister:   &DirectConnectConnectionLister{},
		// Virtual interfaces run over a connection and must be removed before it.
		DependsOn: []string{
			DirectConnectVirtualInterfaceResource,
		},
	})
}

type DirectConnectConnectionLister struct {
	mockSvc DirectConnectConnectionClient
}

func (l *DirectConnectConnectionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DirectConnectConnectionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = directconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &directconnect.DescribeConnectionsInput{
		MaxResults: aws.Int32(100),
	}

	for {
		resp, err := svc.DescribeConnections(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Connections {
			conn := &resp.Connections[i]
			resources = append(resources, &DirectConnectConnection{
				svc:       svc,
				ID:        conn.ConnectionId,
				Name:      conn.ConnectionName,
				State:     string(conn.ConnectionState),
				Bandwidth: conn.Bandwidth,
				Location:  conn.Location,
				LagID:     conn.LagId,
				Partner:   conn.PartnerName,
				Tags:      directConnectTags(conn.Tags),
			})
		}

		if resp.NextToken == nil {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type DirectConnectConnection struct {
	svc       DirectConnectConnectionClient
	ID        *string
	Name      *string
	State     string
	Bandwidth *string
	Location  *string
	LagID     *string
	Partner   *string
	Tags      map[string]string
}

func (r *DirectConnectConnection) Filter() error {
	switch directconnecttypes.ConnectionState(r.State) {
	case directconnecttypes.ConnectionStateDeleting,
		directconnecttypes.ConnectionStateDeleted,
		directconnecttypes.ConnectionStateRejected:
		return fmt.Errorf("connection is %s", r.State)
	default:
		return nil
	}
}

// Remove deletes the connection, which stops its port hour and data transfer charges. Any service
// with a Direct Connect partner has to be canceled with that partner separately.
func (r *DirectConnectConnection) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConnection(ctx, &directconnect.DeleteConnectionInput{
		ConnectionId: r.ID,
	})
	return err
}

func (r *DirectConnectConnection) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DirectConnectConnection) String() string {
	return *r.ID
}

// directConnectTags converts Direct Connect tags into a map so that they are exposed as tag:Key
// properties.
func directConnectTags(tags []directconnecttypes.Tag) map[string]string {
	if len(tags) == 0 {
		return nil
	}
	out := make(map[string]string, len(tags))
	for _, tag := range tags {
		out[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}
	return out
}
