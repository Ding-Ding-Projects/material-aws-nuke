package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/lexmodelsv2"
	lexmodelsv2types "github.com/aws/aws-sdk-go-v2/service/lexmodelsv2/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LexModelsV2TestSetResource = "LexModelsV2TestSet"

// LexModelsV2TestSetClient is the interface for the lexmodelsv2 operations used by the
// LexModelsV2TestSet lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LexModelsV2TestSetClient interface {
	ListTestSets(ctx context.Context, params *lexmodelsv2.ListTestSetsInput,
		optFns ...func(*lexmodelsv2.Options)) (*lexmodelsv2.ListTestSetsOutput, error)
	DeleteTestSet(ctx context.Context, params *lexmodelsv2.DeleteTestSetInput,
		optFns ...func(*lexmodelsv2.Options)) (*lexmodelsv2.DeleteTestSetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LexModelsV2TestSetResource,
		Scope:    nuke.Account,
		Resource: &LexModelsV2TestSet{},
		Lister:   &LexModelsV2TestSetLister{},
	})
}

type LexModelsV2TestSetLister struct {
	mockSvc LexModelsV2TestSetClient
}

func (l *LexModelsV2TestSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LexModelsV2TestSetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lexmodelsv2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lexmodelsv2.ListTestSetsInput{}

	paginator := lexmodelsv2.NewListTestSetsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.TestSets {
			item := &resp.TestSets[i]
			resources = append(resources, &LexModelsV2TestSet{
				svc:         svc,
				ID:          item.TestSetId,
				Name:        item.TestSetName,
				Status:      string(item.Status),
				Description: item.Description,
				CreatedAt:   item.CreationDateTime,
			})
		}
	}

	return resources, nil
}

type LexModelsV2TestSet struct {
	svc         LexModelsV2TestSetClient
	ID          *string
	Name        *string
	Status      string
	Description *string
	CreatedAt   *time.Time
}

func (r *LexModelsV2TestSet) Filter() error {
	if r.Status == string(lexmodelsv2types.TestSetStatusDeleting) {
		return fmt.Errorf("already being deleted")
	}
	return nil
}

func (r *LexModelsV2TestSet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTestSet(ctx, &lexmodelsv2.DeleteTestSetInput{
		TestSetId: r.ID,
	})
	return err
}

func (r *LexModelsV2TestSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LexModelsV2TestSet) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
