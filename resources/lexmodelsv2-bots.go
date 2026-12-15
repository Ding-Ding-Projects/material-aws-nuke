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

const LexModelsV2BotResource = "LexModelsV2Bot"

// LexModelsV2BotClient is the interface for the lexmodelsv2 operations used by the
// LexModelsV2Bot lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LexModelsV2BotClient interface {
	ListBots(ctx context.Context, params *lexmodelsv2.ListBotsInput,
		optFns ...func(*lexmodelsv2.Options)) (*lexmodelsv2.ListBotsOutput, error)
	DeleteBot(ctx context.Context, params *lexmodelsv2.DeleteBotInput,
		optFns ...func(*lexmodelsv2.Options)) (*lexmodelsv2.DeleteBotOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LexModelsV2BotResource,
		Scope:    nuke.Account,
		Resource: &LexModelsV2Bot{},
		Lister:   &LexModelsV2BotLister{},
	})
}

type LexModelsV2BotLister struct {
	mockSvc LexModelsV2BotClient
}

func (l *LexModelsV2BotLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LexModelsV2BotClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lexmodelsv2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lexmodelsv2.ListBotsInput{}

	paginator := lexmodelsv2.NewListBotsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.BotSummaries {
			item := &resp.BotSummaries[i]
			resources = append(resources, &LexModelsV2Bot{
				svc:           svc,
				ID:            item.BotId,
				Name:          item.BotName,
				Status:        string(item.BotStatus),
				Type:          string(item.BotType),
				Description:   item.Description,
				LatestVersion: item.LatestBotVersion,
				LastUpdatedAt: item.LastUpdatedDateTime,
			})
		}
	}

	return resources, nil
}

type LexModelsV2Bot struct {
	svc           LexModelsV2BotClient
	ID            *string
	Name          *string
	Status        string
	Type          string
	Description   *string
	LatestVersion *string
	LastUpdatedAt *time.Time
}

func (r *LexModelsV2Bot) Filter() error {
	if r.Status == string(lexmodelsv2types.BotStatusDeleting) {
		return fmt.Errorf("already being deleted")
	}
	return nil
}

func (r *LexModelsV2Bot) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteBot(ctx, &lexmodelsv2.DeleteBotInput{
		BotId:                  r.ID,
		SkipResourceInUseCheck: true,
	})
	return err
}

func (r *LexModelsV2Bot) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LexModelsV2Bot) String() string {
	return *r.Name
}
