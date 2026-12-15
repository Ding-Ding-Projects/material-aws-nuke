package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dataexchange"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DataExchangeEventActionResource = "DataExchangeEventAction"

// DataExchangeEventActionClient is the interface for the dataexchange operations used by the Data Exchange event
// action lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DataExchangeEventActionClient interface {
	ListEventActions(ctx context.Context, params *dataexchange.ListEventActionsInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.ListEventActionsOutput, error)
	ListTagsForResource(ctx context.Context, params *dataexchange.ListTagsForResourceInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.ListTagsForResourceOutput, error)
	DeleteEventAction(ctx context.Context, params *dataexchange.DeleteEventActionInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.DeleteEventActionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataExchangeEventActionResource,
		Scope:    nuke.Account,
		Resource: &DataExchangeEventAction{},
		Lister:   &DataExchangeEventActionLister{},
	})
}

type DataExchangeEventActionLister struct {
	mockSvc DataExchangeEventActionClient
}

func (l *DataExchangeEventActionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataExchangeEventActionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = dataexchange.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &dataexchange.ListEventActionsInput{}
	paginator := dataexchange.NewListEventActionsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.EventActions {
			item := &resp.EventActions[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &dataexchange.ListTagsForResourceInput{
				ResourceArn: item.Arn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Data Exchange event action: %s",
					aws.ToString(item.Arn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &DataExchangeEventAction{
				svc:       svc,
				ID:        item.Id,
				ARN:       item.Arn,
				CreatedAt: item.CreatedAt,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// DataExchangeEventAction represents a Data Exchange event action.
type DataExchangeEventAction struct {
	svc       DataExchangeEventActionClient
	ID        *string
	ARN       *string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *DataExchangeEventAction) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEventAction(ctx, &dataexchange.DeleteEventActionInput{
		EventActionId: r.ID,
	})
	return err
}

func (r *DataExchangeEventAction) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataExchangeEventAction) String() string {
	return aws.ToString(r.ID)
}
