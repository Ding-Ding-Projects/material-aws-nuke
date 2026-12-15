package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/detective"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DetectiveGraphResource = "DetectiveGraph"

// DetectiveGraphClient is the interface for the detective operations used by the Detective behavior graph lister
// and resource. It exists so the List and Remove paths can be exercised with a mock.
type DetectiveGraphClient interface {
	ListGraphs(ctx context.Context, params *detective.ListGraphsInput,
		optFns ...func(*detective.Options)) (*detective.ListGraphsOutput, error)
	ListTagsForResource(ctx context.Context, params *detective.ListTagsForResourceInput,
		optFns ...func(*detective.Options)) (*detective.ListTagsForResourceOutput, error)
	DeleteGraph(ctx context.Context, params *detective.DeleteGraphInput,
		optFns ...func(*detective.Options)) (*detective.DeleteGraphOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DetectiveGraphResource,
		Scope:    nuke.Account,
		Resource: &DetectiveGraph{},
		Lister:   &DetectiveGraphLister{},
	})
}

type DetectiveGraphLister struct {
	mockSvc DetectiveGraphClient
}

func (l *DetectiveGraphLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DetectiveGraphClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = detective.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &detective.ListGraphsInput{}
	paginator := detective.NewListGraphsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.GraphList {
			item := &resp.GraphList[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &detective.ListTagsForResourceInput{
				ResourceArn: item.Arn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Detective behavior graph: %s",
					aws.ToString(item.Arn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &DetectiveGraph{
				svc:       svc,
				ARN:       item.Arn,
				CreatedAt: item.CreatedTime,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// DetectiveGraph represents a Detective behavior graph.
type DetectiveGraph struct {
	svc       DetectiveGraphClient
	ARN       *string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *DetectiveGraph) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteGraph(ctx, &detective.DeleteGraphInput{
		GraphArn: r.ARN,
	})
	return err
}

func (r *DetectiveGraph) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DetectiveGraph) String() string {
	return aws.ToString(r.ARN)
}
