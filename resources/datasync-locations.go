package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/datasync"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DataSyncLocationResource = "DataSyncLocation"

// DataSyncLocationClient is the subset of the DataSync API used by the location lister and resource.
type DataSyncLocationClient interface {
	ListLocations(ctx context.Context, params *datasync.ListLocationsInput,
		optFns ...func(*datasync.Options)) (*datasync.ListLocationsOutput, error)
	DeleteLocation(ctx context.Context, params *datasync.DeleteLocationInput,
		optFns ...func(*datasync.Options)) (*datasync.DeleteLocationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataSyncLocationResource,
		Scope:    nuke.Account,
		Resource: &DataSyncLocation{},
		Lister:   &DataSyncLocationLister{},
		// Tasks reference their source and destination locations, so remove tasks first.
		DependsOn: []string{
			DataSyncTaskResource,
		},
	})
}

type DataSyncLocationLister struct {
	mockSvc DataSyncLocationClient
}

func (l *DataSyncLocationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataSyncLocationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = datasync.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := datasync.NewListLocationsPaginator(svc, &datasync.ListLocationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, location := range resp.Locations {
			resources = append(resources, &DataSyncLocation{
				svc: svc,
				ARN: location.LocationArn,
				URI: location.LocationUri,
			})
		}
	}

	return resources, nil
}

type DataSyncLocation struct {
	svc DataSyncLocationClient
	ARN *string
	URI *string
}

func (r *DataSyncLocation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLocation(ctx, &datasync.DeleteLocationInput{
		LocationArn: r.ARN,
	})
	return err
}

func (r *DataSyncLocation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataSyncLocation) String() string {
	return *r.ARN
}
