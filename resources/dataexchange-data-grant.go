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

const DataExchangeDataGrantResource = "DataExchangeDataGrant"

// DataExchangeDataGrantClient is the interface for the dataexchange operations used by the Data Exchange data
// grant lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DataExchangeDataGrantClient interface {
	ListDataGrants(ctx context.Context, params *dataexchange.ListDataGrantsInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.ListDataGrantsOutput, error)
	ListTagsForResource(ctx context.Context, params *dataexchange.ListTagsForResourceInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.ListTagsForResourceOutput, error)
	DeleteDataGrant(ctx context.Context, params *dataexchange.DeleteDataGrantInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.DeleteDataGrantOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataExchangeDataGrantResource,
		Scope:    nuke.Account,
		Resource: &DataExchangeDataGrant{},
		Lister:   &DataExchangeDataGrantLister{},
	})
}

type DataExchangeDataGrantLister struct {
	mockSvc DataExchangeDataGrantClient
}

func (l *DataExchangeDataGrantLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataExchangeDataGrantClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = dataexchange.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &dataexchange.ListDataGrantsInput{}
	paginator := dataexchange.NewListDataGrantsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DataGrantSummaries {
			item := &resp.DataGrantSummaries[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &dataexchange.ListTagsForResourceInput{
				ResourceArn: item.Arn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Data Exchange data grant: %s",
					aws.ToString(item.Arn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &DataExchangeDataGrant{
				svc:               svc,
				ID:                item.Id,
				ARN:               item.Arn,
				Name:              item.Name,
				DataSetID:         item.DataSetId,
				ReceiverPrincipal: item.ReceiverPrincipal,
				AcceptanceState:   string(item.AcceptanceState),
				CreatedAt:         item.CreatedAt,
				Tags:              tags,
			})
		}
	}

	return resources, nil
}

// DataExchangeDataGrant represents a Data Exchange data grant.
type DataExchangeDataGrant struct {
	svc               DataExchangeDataGrantClient
	ID                *string
	ARN               *string
	Name              *string
	DataSetID         *string
	ReceiverPrincipal *string
	AcceptanceState   string
	CreatedAt         *time.Time
	Tags              map[string]string
}

func (r *DataExchangeDataGrant) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataGrant(ctx, &dataexchange.DeleteDataGrantInput{
		DataGrantId: r.ID,
	})
	return err
}

func (r *DataExchangeDataGrant) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataExchangeDataGrant) String() string {
	return aws.ToString(r.Name)
}
