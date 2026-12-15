package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/omics"
	omicstypes "github.com/aws/aws-sdk-go-v2/service/omics/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OmicsRunCacheResource = "OmicsRunCache"

// OmicsRunCacheClient is the subset of the HealthOmics API used by the run cache lister and resource.
type OmicsRunCacheClient interface {
	ListRunCaches(ctx context.Context, params *omics.ListRunCachesInput,
		optFns ...func(*omics.Options)) (*omics.ListRunCachesOutput, error)
	DeleteRunCache(ctx context.Context, params *omics.DeleteRunCacheInput,
		optFns ...func(*omics.Options)) (*omics.DeleteRunCacheOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsRunCacheResource,
		Scope:    nuke.Account,
		Resource: &OmicsRunCache{},
		Lister:   &OmicsRunCacheLister{},
	})
}

type OmicsRunCacheLister struct {
	mockSvc OmicsRunCacheClient
}

func (l *OmicsRunCacheLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsRunCacheClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListRunCachesPaginator(svc, &omics.ListRunCachesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, cache := range resp.Items {
			resources = append(resources, &OmicsRunCache{
				svc:           svc,
				ID:            cache.Id,
				Name:          cache.Name,
				ARN:           cache.Arn,
				Status:        string(cache.Status),
				CacheBehavior: string(cache.CacheBehavior),
				CacheS3URI:    cache.CacheS3Uri,
				CreationTime:  cache.CreationTime,
			})
		}
	}

	return resources, nil
}

type OmicsRunCache struct {
	svc           OmicsRunCacheClient
	ID            *string
	Name          *string
	ARN           *string
	Status        string
	CacheBehavior string
	CacheS3URI    *string
	CreationTime  *time.Time
}

func (r *OmicsRunCache) Filter() error {
	if r.Status == string(omicstypes.RunCacheStatusDeleted) {
		return fmt.Errorf("already deleted")
	}
	return nil
}

// Remove deletes the run cache metadata. The cached data in Amazon S3 is left in place and is
// handled by the S3 resources.
func (r *OmicsRunCache) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRunCache(ctx, &omics.DeleteRunCacheInput{
		Id: r.ID,
	})
	return err
}

func (r *OmicsRunCache) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsRunCache) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
