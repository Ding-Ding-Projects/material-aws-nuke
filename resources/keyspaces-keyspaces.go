package resources

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/keyspaces"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const KeyspacesKeyspaceResource = "KeyspacesKeyspace"

// KeyspacesKeyspaceClient is the subset of the Amazon Keyspaces API used by the keyspace lister and
// resource.
type KeyspacesKeyspaceClient interface {
	ListKeyspaces(ctx context.Context, params *keyspaces.ListKeyspacesInput,
		optFns ...func(*keyspaces.Options)) (*keyspaces.ListKeyspacesOutput, error)
	DeleteKeyspace(ctx context.Context, params *keyspaces.DeleteKeyspaceInput,
		optFns ...func(*keyspaces.Options)) (*keyspaces.DeleteKeyspaceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     KeyspacesKeyspaceResource,
		Scope:    nuke.Account,
		Resource: &KeyspacesKeyspace{},
		Lister:   &KeyspacesKeyspaceLister{},
	})
}

type KeyspacesKeyspaceLister struct {
	mockSvc KeyspacesKeyspaceClient
}

func (l *KeyspacesKeyspaceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc KeyspacesKeyspaceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = keyspaces.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := keyspaces.NewListKeyspacesPaginator(svc, &keyspaces.ListKeyspacesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, ks := range resp.Keyspaces {
			resources = append(resources, &KeyspacesKeyspace{
				svc:                 svc,
				Name:                ks.KeyspaceName,
				ARN:                 ks.ResourceArn,
				ReplicationStrategy: string(ks.ReplicationStrategy),
			})
		}
	}

	return resources, nil
}

type KeyspacesKeyspace struct {
	svc                 KeyspacesKeyspaceClient
	Name                *string
	ARN                 *string
	ReplicationStrategy string
}

// keyspacesSystemKeyspaces are the keyspaces Amazon Keyspaces creates in every account.
var keyspacesSystemKeyspaces = map[string]struct{}{
	"system":                  {},
	"system_schema":           {},
	"system_schema_mcs":       {},
	"system_multiregion_info": {},
}

// Filter skips the system keyspaces, which cannot be deleted.
func (r *KeyspacesKeyspace) Filter() error {
	if _, ok := keyspacesSystemKeyspaces[aws.ToString(r.Name)]; ok {
		return fmt.Errorf("cannot delete system keyspace")
	}
	return nil
}

// Remove deletes the keyspace. Amazon Keyspaces deletes every table in the keyspace with it.
func (r *KeyspacesKeyspace) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteKeyspace(ctx, &keyspaces.DeleteKeyspaceInput{
		KeyspaceName: r.Name,
	})
	return err
}

func (r *KeyspacesKeyspace) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *KeyspacesKeyspace) String() string {
	return *r.Name
}
