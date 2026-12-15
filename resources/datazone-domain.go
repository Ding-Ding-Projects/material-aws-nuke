package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/datazone"
	datazonetypes "github.com/aws/aws-sdk-go-v2/service/datazone/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DataZoneDomainResource = "DataZoneDomain"

// DataZoneDomainClient is the interface for the datazone operations used by the DataZone domain lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type DataZoneDomainClient interface {
	ListDomains(ctx context.Context, params *datazone.ListDomainsInput,
		optFns ...func(*datazone.Options)) (*datazone.ListDomainsOutput, error)
	ListTagsForResource(ctx context.Context, params *datazone.ListTagsForResourceInput,
		optFns ...func(*datazone.Options)) (*datazone.ListTagsForResourceOutput, error)
	DeleteDomain(ctx context.Context, params *datazone.DeleteDomainInput,
		optFns ...func(*datazone.Options)) (*datazone.DeleteDomainOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DataZoneDomainResource,
		Scope:    nuke.Account,
		Resource: &DataZoneDomain{},
		Lister:   &DataZoneDomainLister{},
	})
}

type DataZoneDomainLister struct {
	mockSvc DataZoneDomainClient
}

func (l *DataZoneDomainLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DataZoneDomainClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = datazone.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &datazone.ListDomainsInput{}
	paginator := datazone.NewListDomainsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &datazone.ListTagsForResourceInput{
				ResourceArn: item.Arn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for DataZone domain: %s",
					aws.ToString(item.Arn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &DataZoneDomain{
				svc:           svc,
				ID:            item.Id,
				ARN:           item.Arn,
				Name:          item.Name,
				Status:        string(item.Status),
				DomainVersion: string(item.DomainVersion),
				CreatedAt:     item.CreatedAt,
				Tags:          tags,
			})
		}
	}

	return resources, nil
}

// DataZoneDomain represents a DataZone domain.
type DataZoneDomain struct {
	svc           DataZoneDomainClient
	ID            *string
	ARN           *string
	Name          *string
	Status        string
	DomainVersion string
	CreatedAt     *time.Time
	Tags          map[string]string
}

func (r *DataZoneDomain) Filter() error {
	if r.Status == string(datazonetypes.DomainStatusDeleted) {
		return fmt.Errorf("domain already deleted")
	}
	return nil
}

func (r *DataZoneDomain) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDomain(ctx, &datazone.DeleteDomainInput{
		Identifier:    r.ID,
		CascadeDelete: aws.Bool(true),
	})
	return err
}

func (r *DataZoneDomain) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DataZoneDomain) String() string {
	return aws.ToString(r.Name)
}
