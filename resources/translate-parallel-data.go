package resources

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/translate"
	translatetypes "github.com/aws/aws-sdk-go-v2/service/translate/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const TranslateParallelDataResource = "TranslateParallelData"

func init() {
	registry.Register(&registry.Registration{
		Name:     TranslateParallelDataResource,
		Scope:    nuke.Account,
		Resource: &TranslateParallelData{},
		Lister:   &TranslateParallelDataLister{},
	})
}

type TranslateParallelDataLister struct {
	mockSvc TranslateClient
}

func (l *TranslateParallelDataLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newTranslateClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := translate.NewListParallelDataPaginator(svc, &translate.ListParallelDataInput{
		MaxResults: aws.Int32(500),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ParallelDataPropertiesList {
			data := &resp.ParallelDataPropertiesList[i]
			resources = append(resources, &TranslateParallelData{
				svc:                svc,
				Name:               data.Name,
				ARN:                data.Arn,
				Status:             string(data.Status),
				SourceLanguageCode: data.SourceLanguageCode,
				CreatedAt:          data.CreatedAt,
				LastUpdatedAt:      data.LastUpdatedAt,
			})
		}
	}

	return resources, nil
}

type TranslateParallelData struct {
	svc                TranslateClient
	Name               *string
	ARN                *string
	Status             string
	SourceLanguageCode *string
	CreatedAt          *time.Time
	LastUpdatedAt      *time.Time
}

func (r *TranslateParallelData) Filter() error {
	if r.Status == string(translatetypes.ParallelDataStatusDeleting) {
		return errors.New("parallel data is already being deleted")
	}
	return nil
}

func (r *TranslateParallelData) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteParallelData(ctx, &translate.DeleteParallelDataInput{
		Name: r.Name,
	})
	return err
}

func (r *TranslateParallelData) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *TranslateParallelData) String() string {
	return *r.Name
}
