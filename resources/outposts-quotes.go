package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/outposts"
	outpoststypes "github.com/aws/aws-sdk-go-v2/service/outposts/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OutpostsQuoteResource = "OutpostsQuote"

// OutpostsQuoteClient is the interface for the outposts operations
// that the OutpostsQuote lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type OutpostsQuoteClient interface {
	ListQuotes(ctx context.Context,
		params *outposts.ListQuotesInput, optFns ...func(*outposts.Options),
	) (*outposts.ListQuotesOutput, error)
	DeleteQuote(ctx context.Context,
		params *outposts.DeleteQuoteInput, optFns ...func(*outposts.Options),
	) (*outposts.DeleteQuoteOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OutpostsQuoteResource,
		Scope:    nuke.Account,
		Resource: &OutpostsQuote{},
		Lister:   &OutpostsQuoteLister{},
	})
}

type OutpostsQuoteLister struct {
	mockSvc OutpostsQuoteClient
}

func (l *OutpostsQuoteLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OutpostsQuoteClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = outposts.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := outposts.NewListQuotesPaginator(svc, &outposts.ListQuotesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Quotes {
			item := &resp.Quotes[i]
			newResource := &OutpostsQuote{
				svc:         svc,
				ID:          item.QuoteId,
				OutpostARN:  item.OutpostArn,
				Status:      string(item.QuoteStatus),
				CountryCode: item.CountryCode,
				Description: item.Description,
				CreatedAt:   item.CreatedDate,
				ExpiresAt:   item.ExpirationDate,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type OutpostsQuote struct {
	svc         OutpostsQuoteClient
	ID          *string
	OutpostARN  *string
	Status      string
	CountryCode *string
	Description *string
	CreatedAt   *time.Time
	ExpiresAt   *time.Time
}

func (r *OutpostsQuote) Filter() error {
	if r.Status == string(outpoststypes.QuoteStatusOrderSubmitted) {
		return fmt.Errorf("quote has a submitted order and cannot be deleted")
	}

	return nil
}

func (r *OutpostsQuote) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteQuote(ctx, &outposts.DeleteQuoteInput{
		QuoteIdentifier: r.ID,
	})
	return err
}

func (r *OutpostsQuote) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OutpostsQuote) String() string {
	return ptr.ToString(r.ID)
}
