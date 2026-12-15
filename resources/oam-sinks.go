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

const OAMSinkResource = "OAMSink"

// OAMSinkClient is the interface for the oam operations
// that the OAMSink lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type OAMSinkClient interface {
	ListSinks(ctx context.Context,
		params *oam.ListSinksInput, optFns ...func(*oam.Options),
	) (*oam.ListSinksOutput, error)
	ListTagsForResource(ctx context.Context,
		params *oam.ListTagsForResourceInput, optFns ...func(*oam.Options),
	) (*oam.ListTagsForResourceOutput, error)
	DeleteSink(ctx context.Context,
		params *oam.DeleteSinkInput, optFns ...func(*oam.Options),
	) (*oam.DeleteSinkOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OAMSinkResource,
		Scope:    nuke.Account,
		Resource: &OAMSink{},
		Lister:   &OAMSinkLister{},
	})
}

type OAMSinkLister struct {
	mockSvc OAMSinkClient
}

// List returns the Observability Access Manager sinks in this monitoring account. A sink can only
// be deleted after every link to it is removed, which happens in the source accounts.
func (l *OAMSinkLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OAMSinkClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = oam.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := oam.NewListSinksPaginator(svc, &oam.ListSinksInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			newResource := &OAMSink{
				svc:  svc,
				ID:   item.Id,
				Name: item.Name,
				ARN:  item.Arn,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &oam.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for OAMSink: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type OAMSink struct {
	svc  OAMSinkClient
	ID   *string
	Name *string
	ARN  *string
	Tags map[string]string
}

func (r *OAMSink) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSink(ctx, &oam.DeleteSinkInput{
		Identifier: r.ARN,
	})
	return err
}

func (r *OAMSink) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OAMSink) String() string {
	return ptr.ToString(r.Name)
}
