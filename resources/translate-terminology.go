package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/translate"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const TranslateTerminologyResource = "TranslateTerminology"

// TranslateClient is the subset of the Amazon Translate API used by the terminology and parallel
// data handlers.
type TranslateClient interface {
	ListTerminologies(ctx context.Context, params *translate.ListTerminologiesInput,
		optFns ...func(*translate.Options)) (*translate.ListTerminologiesOutput, error)
	DeleteTerminology(ctx context.Context, params *translate.DeleteTerminologyInput,
		optFns ...func(*translate.Options)) (*translate.DeleteTerminologyOutput, error)
	ListParallelData(ctx context.Context, params *translate.ListParallelDataInput,
		optFns ...func(*translate.Options)) (*translate.ListParallelDataOutput, error)
	DeleteParallelData(ctx context.Context, params *translate.DeleteParallelDataInput,
		optFns ...func(*translate.Options)) (*translate.DeleteParallelDataOutput, error)
}

// newTranslateClient returns the mock when one is set, otherwise a real client.
func newTranslateClient(mockSvc TranslateClient, opts *nuke.ListerOpts) TranslateClient {
	if mockSvc != nil {
		return mockSvc
	}
	return translate.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     TranslateTerminologyResource,
		Scope:    nuke.Account,
		Resource: &TranslateTerminology{},
		Lister:   &TranslateTerminologyLister{},
	})
}

type TranslateTerminologyLister struct {
	mockSvc TranslateClient
}

func (l *TranslateTerminologyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newTranslateClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := translate.NewListTerminologiesPaginator(svc, &translate.ListTerminologiesInput{
		MaxResults: aws.Int32(500),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.TerminologyPropertiesList {
			terminology := &resp.TerminologyPropertiesList[i]
			resources = append(resources, &TranslateTerminology{
				svc:                svc,
				Name:               terminology.Name,
				ARN:                terminology.Arn,
				SourceLanguageCode: terminology.SourceLanguageCode,
				Directionality:     string(terminology.Directionality),
				Format:             string(terminology.Format),
				CreatedAt:          terminology.CreatedAt,
				LastUpdatedAt:      terminology.LastUpdatedAt,
			})
		}
	}

	return resources, nil
}

type TranslateTerminology struct {
	svc                TranslateClient
	Name               *string
	ARN                *string
	SourceLanguageCode *string
	Directionality     string
	Format             string
	CreatedAt          *time.Time
	LastUpdatedAt      *time.Time
}

func (r *TranslateTerminology) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTerminology(ctx, &translate.DeleteTerminologyInput{
		Name: r.Name,
	})
	return err
}

func (r *TranslateTerminology) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *TranslateTerminology) String() string {
	return *r.Name
}
