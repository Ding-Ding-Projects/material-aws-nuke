package resources

import (
	"context"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/oam"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OAMLinkResource = "OAMLink"

// OAMLinkClient is the interface for the oam operations
// that the OAMLink lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type OAMLinkClient interface {
	ListLinks(ctx context.Context,
		params *oam.ListLinksInput, optFns ...func(*oam.Options),
	) (*oam.ListLinksOutput, error)
	ListTagsForResource(ctx context.Context,
		params *oam.ListTagsForResourceInput, optFns ...func(*oam.Options),
	) (*oam.ListTagsForResourceOutput, error)
	DeleteLink(ctx context.Context,
		params *oam.DeleteLinkInput, optFns ...func(*oam.Options),
	) (*oam.DeleteLinkOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OAMLinkResource,
		Scope:    nuke.Account,
		Resource: &OAMLink{},
		Lister:   &OAMLinkLister{},
	})
}

type OAMLinkLister struct {
	mockSvc OAMLinkClient
}

func (l *OAMLinkLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OAMLinkClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = oam.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := oam.NewListLinksPaginator(svc, &oam.ListLinksInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			newResource := &OAMLink{
				svc:     svc,
				ID:      item.Id,
				Label:   item.Label,
				ARN:     item.Arn,
				SinkARN: item.SinkArn,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &oam.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for OAMLink: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type OAMLink struct {
	svc     OAMLinkClient
	ID      *string
	Label   *string
	ARN     *string
	SinkARN *string
	Tags    map[string]string
}

func (r *OAMLink) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLink(ctx, &oam.DeleteLinkInput{
		Identifier: r.ARN,
	})
	return err
}

func (r *OAMLink) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OAMLink) String() string {
	return ptr.ToString(r.ID)
}
