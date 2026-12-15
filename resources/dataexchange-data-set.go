package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dataexchange"
	dataexchangetypes "github.com/aws/aws-sdk-go-v2/service/dataexchange/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DataExchangeDataSetResource = "DataExchangeDataSet"

// DataExchangeDataSetClient is the interface for the dataexchange operations used by the Data Exchange data set
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DataExchangeDataSetClient interface {
	ListDataSets(ctx context.Context, params *dataexchange.ListDataSetsInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.ListDataSetsOutput, error)
	ListTagsForResource(ctx context.Context, params *dataexchange.ListTagsForResourceInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.ListTagsForResourceOutput, error)
	DeleteDataSet(ctx context.Context, params *dataexchange.DeleteDataSetInput,
		optFns ...func(*dataexchange.Options)) (*dataexchange.DeleteDataSetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataExchangeDataSetResource,
		Scope:    nuke.Account,
		Resource: &DataExchangeDataSet{},
		Lister:   &DataExchangeDataSetLister{},
		DependsOn: []string{
			DataExchangeEventActionResource,
			DataExchangeDataGrantResource,
		},
	})
}

type DataExchangeDataSetLister struct {
	mockSvc DataExchangeDataSetClient
}

func (l *DataExchangeDataSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataExchangeDataSetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = dataexchange.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &dataexchange.ListDataSetsInput{}
	paginator := dataexchange.NewListDataSetsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DataSets {
			item := &resp.DataSets[i]
			tags := map[string]string{}
			if item.Origin != dataexchangetypes.OriginEntitled {
				tagsResp, err := svc.ListTagsForResource(ctx, &dataexchange.ListTagsForResourceInput{
					ResourceArn: item.Arn,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for Data Exchange data set: %s",
						aws.ToString(item.Arn))
				} else {
					for k, v := range tagsResp.Tags {
						tags[k] = v
					}
				}
			}

			resources = append(resources, &DataExchangeDataSet{
				svc:       svc,
				ID:        item.Id,
				ARN:       item.Arn,
				Name:      item.Name,
				Origin:    string(item.Origin),
				AssetType: string(item.AssetType),
				CreatedAt: item.CreatedAt,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// DataExchangeDataSet represents a Data Exchange data set.
type DataExchangeDataSet struct {
	svc       DataExchangeDataSetClient
	ID        *string
	ARN       *string
	Name      *string
	Origin    string
	AssetType string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *DataExchangeDataSet) Filter() error {
	if r.Origin == string(dataexchangetypes.OriginEntitled) {
		return fmt.Errorf("cannot delete a data set the account is entitled to")
	}
	return nil
}

func (r *DataExchangeDataSet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataSet(ctx, &dataexchange.DeleteDataSetInput{
		DataSetId: r.ID,
	})
	return err
}

func (r *DataExchangeDataSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataExchangeDataSet) String() string {
	return aws.ToString(r.Name)
}
