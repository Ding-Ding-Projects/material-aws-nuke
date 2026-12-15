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

const WellArchitectedLensResource = "WellArchitectedLens"

func init() {
	registry.Register(&registry.Registration{
		Name:     WellArchitectedLensResource,
		Scope:    nuke.Account,
		Resource: &WellArchitectedLens{},
		Lister:   &WellArchitectedLensLister{},
		// Workloads and review templates that use a custom lens are removed first.
		DependsOn: []string{
			WellArchitectedWorkloadResource,
			WellArchitectedReviewTemplateResource,
		},
	})
}

type WellArchitectedLensLister struct {
	mockSvc WellArchitectedClient
}

// List returns the custom lenses this account owns. AWS official lenses and lenses shared from
// other accounts are excluded by asking for CUSTOM_SELF only.
func (l *WellArchitectedLensLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWellArchitectedClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := wellarchitected.NewListLensesPaginator(svc, &wellarchitected.ListLensesInput{
		LensType:   watypes.LensTypeCustomSelf,
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.LensSummaries {
			lens := &resp.LensSummaries[i]
			resources = append(resources, &WellArchitectedLens{
				svc:       svc,
				ARN:       lens.LensArn,
				Alias:     lens.LensAlias,
				Name:      lens.LensName,
				Type:      string(lens.LensType),
				Status:    string(lens.LensStatus),
				Version:   lens.LensVersion,
				Owner:     lens.Owner,
				CreatedAt: lens.CreatedAt,
				UpdatedAt: lens.UpdatedAt,
			})
		}
	}

	return resources, nil
}

type WellArchitectedLens struct {
	svc       WellArchitectedClient
	ARN       *string
	Alias     *string
	Name      *string
	Type      string
	Status    string
	Version   *string
	Owner     *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

// Remove deletes every version of the custom lens, both draft and published. Custom lenses are
// addressed by their ARN.
func (r *WellArchitectedLens) Remove(ctx context.Context) error {
	alias := r.ARN
	if alias == nil {
		alias = r.Alias
	}

	_, err := r.svc.DeleteLens(ctx, &wellarchitected.DeleteLensInput{
		LensAlias:  alias,
		LensStatus: watypes.LensStatusTypeAll,
	})
	return err
}

func (r *WellArchitectedLens) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WellArchitectedLens) String() string {
	return *r.Name
}
