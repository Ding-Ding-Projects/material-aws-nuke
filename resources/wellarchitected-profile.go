package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"
	watypes "github.com/aws/aws-sdk-go-v2/service/wellarchitected/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WellArchitectedProfileResource = "WellArchitectedProfile"

func init() {
	registry.Register(&registry.Registration{
		Name:     WellArchitectedProfileResource,
		Scope:    nuke.Account,
		Resource: &WellArchitectedProfile{},
		Lister:   &WellArchitectedProfileLister{},
		// Workloads that have the profile applied are removed first.
		DependsOn: []string{
			WellArchitectedWorkloadResource,
		},
	})
}

type WellArchitectedProfileLister struct {
	mockSvc WellArchitectedClient
}

// List returns the profiles this account owns; profiles shared from other accounts are excluded.
func (l *WellArchitectedProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWellArchitectedClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := wellarchitected.NewListProfilesPaginator(svc, &wellarchitected.ListProfilesInput{
		ProfileOwnerType: watypes.ProfileOwnerTypeSelf,
		MaxResults:       aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ProfileSummaries {
			profile := &resp.ProfileSummaries[i]
			resources = append(resources, &WellArchitectedProfile{
				svc:       svc,
				ARN:       profile.ProfileArn,
				Name:      profile.ProfileName,
				Version:   profile.ProfileVersion,
				Owner:     profile.Owner,
				CreatedAt: profile.CreatedAt,
				UpdatedAt: profile.UpdatedAt,
			})
		}
	}

	return resources, nil
}

type WellArchitectedProfile struct {
	svc       WellArchitectedClient
	ARN       *string
	Name      *string
	Version   *string
	Owner     *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

func (r *WellArchitectedProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteProfile(ctx, &wellarchitected.DeleteProfileInput{
		ProfileArn: r.ARN,
	})
	return err
}

func (r *WellArchitectedProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WellArchitectedProfile) String() string {
	return *r.Name
}
