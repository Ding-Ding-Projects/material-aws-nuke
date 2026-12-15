package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/location"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LocationKeyResource = "LocationKey"

// LocationKeyClient is the interface for the location operations used by the
// LocationKey lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LocationKeyClient interface {
	ListKeys(ctx context.Context, params *location.ListKeysInput,
		optFns ...func(*location.Options)) (*location.ListKeysOutput, error)
	DeleteKey(ctx context.Context, params *location.DeleteKeyInput,
		optFns ...func(*location.Options)) (*location.DeleteKeyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LocationKeyResource,
		Scope:    nuke.Account,
		Resource: &LocationKey{},
		Lister:   &LocationKeyLister{},
	})
}

type LocationKeyLister struct {
	mockSvc LocationKeyClient
}

func (l *LocationKeyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LocationKeyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = location.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &location.ListKeysInput{}

	paginator := location.NewListKeysPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Entries {
			item := &resp.Entries[i]
			resources = append(resources, &LocationKey{
				svc:         svc,
				Name:        item.KeyName,
				Description: item.Description,
				ExpiresAt:   item.ExpireTime,
				CreatedAt:   item.CreateTime,
				UpdatedAt:   item.UpdateTime,
			})
		}
	}

	return resources, nil
}

type LocationKey struct {
	svc         LocationKeyClient
	Name        *string
	Description *string
	ExpiresAt   *time.Time
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *LocationKey) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteKey(ctx, &location.DeleteKeyInput{
		KeyName:     r.Name,
		ForceDelete: aws.Bool(true),
	})
	return err
}

func (r *LocationKey) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LocationKey) String() string {
	return *r.Name
}
