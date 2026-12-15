package resources

import (
	"context"
	"errors"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/resiliencehub"
	resiliencehubtypes "github.com/aws/aws-sdk-go-v2/service/resiliencehub/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ResilienceHubAppResource = "ResilienceHubApp"

// ResilienceHubAppClient is the subset of the Resilience Hub API used by the app lister and resource.
type ResilienceHubAppClient interface {
	ListApps(ctx context.Context, params *resiliencehub.ListAppsInput,
		optFns ...func(*resiliencehub.Options)) (*resiliencehub.ListAppsOutput, error)
	DeleteApp(ctx context.Context, params *resiliencehub.DeleteAppInput,
		optFns ...func(*resiliencehub.Options)) (*resiliencehub.DeleteAppOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ResilienceHubAppResource,
		Scope:    nuke.Account,
		Resource: &ResilienceHubApp{},
		Lister:   &ResilienceHubAppLister{},
	})
}

type ResilienceHubAppLister struct {
	mockSvc ResilienceHubAppClient
}

func (l *ResilienceHubAppLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ResilienceHubAppClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = resiliencehub.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := resiliencehub.NewListAppsPaginator(svc, &resiliencehub.ListAppsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AppSummaries {
			app := &resp.AppSummaries[i]
			resources = append(resources, &ResilienceHubApp{
				svc:                svc,
				ARN:                app.AppArn,
				Name:               app.Name,
				Status:             string(app.Status),
				ComplianceStatus:   string(app.ComplianceStatus),
				AssessmentSchedule: string(app.AssessmentSchedule),
				CreationTime:       app.CreationTime,
			})
		}
	}

	return resources, nil
}

type ResilienceHubApp struct {
	svc                ResilienceHubAppClient
	ARN                *string
	Name               *string
	Status             string
	ComplianceStatus   string
	AssessmentSchedule string
	CreationTime       *time.Time
}

func (r *ResilienceHubApp) Filter() error {
	if r.Status == string(resiliencehubtypes.AppStatusTypeDeleting) {
		return errors.New("app is already being deleted")
	}
	return nil
}

// Remove deletes the application. ForceDelete is set so that an application that still has
// assessments or input sources attached is removed together with them.
func (r *ResilienceHubApp) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteApp(ctx, &resiliencehub.DeleteAppInput{
		AppArn:      r.ARN,
		ForceDelete: aws.Bool(true),
	})
	return err
}

func (r *ResilienceHubApp) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ResilienceHubApp) String() string {
	return *r.Name
}
