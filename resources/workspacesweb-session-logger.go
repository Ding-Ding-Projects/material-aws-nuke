package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WorkSpacesWebSessionLoggerResource = "WorkSpacesWebSessionLogger"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebSessionLoggerResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebSessionLogger{},
		Lister:   &WorkSpacesWebSessionLoggerLister{},
		// A session logger cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebSessionLoggerLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebSessionLoggerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListSessionLoggersPaginator(svc, &workspacesweb.ListSessionLoggersInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SessionLoggers {
			item := &resp.SessionLoggers[i]
			resources = append(resources, &WorkSpacesWebSessionLogger{
				svc:          svc,
				ARN:          item.SessionLoggerArn,
				DisplayName:  item.DisplayName,
				CreationDate: item.CreationDate,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebSessionLogger struct {
	svc          WorkSpacesWebClient
	ARN          *string
	DisplayName  *string
	CreationDate *time.Time
}

func (r *WorkSpacesWebSessionLogger) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSessionLogger(ctx, &workspacesweb.DeleteSessionLoggerInput{
		SessionLoggerArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebSessionLogger) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebSessionLogger) String() string {
	return *r.ARN
}
