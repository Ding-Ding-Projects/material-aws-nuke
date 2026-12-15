package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/b2bi"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const B2BiProfileResource = "B2BiProfile"

// B2BiProfileClient is the subset of the B2B Data Interchange API used by the profile lister and resource,
// so both can be exercised with a mock.
type B2BiProfileClient interface {
	ListProfiles(ctx context.Context, params *b2bi.ListProfilesInput,
		optFns ...func(*b2bi.Options)) (*b2bi.ListProfilesOutput, error)
	DeleteProfile(ctx context.Context, params *b2bi.DeleteProfileInput,
		optFns ...func(*b2bi.Options)) (*b2bi.DeleteProfileOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     B2BiProfileResource,
		Scope:    nuke.Account,
		Resource: &B2BiProfile{},
		Lister:   &B2BiProfileLister{},
		// A profile cannot be deleted while partnerships still belong to it.
		DependsOn: []string{
			B2BiPartnershipResource,
		},
	})
}

type B2BiProfileLister struct {
	mockSvc B2BiProfileClient
}

func (l *B2BiProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc B2BiProfileClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = b2bi.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := b2bi.NewListProfilesPaginator(svc, &b2bi.ListProfilesInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Profiles {
			item := &resp.Profiles[i]
			resources = append(resources, &B2BiProfile{
				svc:          svc,
				ID:           item.ProfileId,
				Name:         item.Name,
				BusinessName: item.BusinessName,
				CreatedAt:    item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type B2BiProfile struct {
	svc          B2BiProfileClient
	ID           *string
	Name         *string
	BusinessName *string
	CreatedAt    *time.Time
}

func (r *B2BiProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteProfile(ctx, &b2bi.DeleteProfileInput{
		ProfileId: r.ID,
	})
	return err
}

func (r *B2BiProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *B2BiProfile) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
