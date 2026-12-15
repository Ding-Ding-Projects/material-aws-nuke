package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/omics"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OmicsRunGroupResource = "OmicsRunGroup"

// OmicsRunGroupClient is the subset of the HealthOmics API used by the run group lister and resource.
type OmicsRunGroupClient interface {
	ListRunGroups(ctx context.Context, params *omics.ListRunGroupsInput,
		optFns ...func(*omics.Options)) (*omics.ListRunGroupsOutput, error)
	DeleteRunGroup(ctx context.Context, params *omics.DeleteRunGroupInput,
		optFns ...func(*omics.Options)) (*omics.DeleteRunGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsRunGroupResource,
		Scope:    nuke.Account,
		Resource: &OmicsRunGroup{},
		Lister:   &OmicsRunGroupLister{},
	})
}

type OmicsRunGroupLister struct {
	mockSvc OmicsRunGroupClient
}

func (l *OmicsRunGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsRunGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListRunGroupsPaginator(svc, &omics.ListRunGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, group := range resp.Items {
			resources = append(resources, &OmicsRunGroup{
				svc:          svc,
				ID:           group.Id,
				Name:         group.Name,
				ARN:          group.Arn,
				MaxCpus:      group.MaxCpus,
				MaxRuns:      group.MaxRuns,
				CreationTime: group.CreationTime,
			})
		}
	}

	return resources, nil
}

type OmicsRunGroup struct {
	svc          OmicsRunGroupClient
	ID           *string
	Name         *string
	ARN          *string
	MaxCpus      *int32
	MaxRuns      *int32
	CreationTime *time.Time
}

func (r *OmicsRunGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRunGroup(ctx, &omics.DeleteRunGroupInput{
		Id: r.ID,
	})
	return err
}

func (r *OmicsRunGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsRunGroup) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
