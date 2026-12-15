package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKVoiceSIPMediaApplicationResource = "ChimeSDKVoiceSIPMediaApplication"

// ChimeSDKVoiceSIPMediaApplicationClient is the subset of the Chime SDK Voice API used by the SIP
// media application lister and resource, so both can be exercised with a mock.
type ChimeSDKVoiceSIPMediaApplicationClient interface {
	ListSipMediaApplications(ctx context.Context, params *chimesdkvoice.ListSipMediaApplicationsInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListSipMediaApplicationsOutput, error)
	DeleteSipMediaApplication(ctx context.Context, params *chimesdkvoice.DeleteSipMediaApplicationInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteSipMediaApplicationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKVoiceSIPMediaApplicationResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKVoiceSIPMediaApplication{},
		Lister:   &ChimeSDKVoiceSIPMediaApplicationLister{},
		// A SIP media application cannot be deleted while SIP rules still route calls to it.
		DependsOn: []string{
			ChimeSDKVoiceSIPRuleResource,
		},
	})
}

type ChimeSDKVoiceSIPMediaApplicationLister struct {
	mockSvc ChimeSDKVoiceSIPMediaApplicationClient
}

func (l *ChimeSDKVoiceSIPMediaApplicationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKVoiceSIPMediaApplicationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkvoice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkvoice.NewListSipMediaApplicationsPaginator(svc, &chimesdkvoice.ListSipMediaApplicationsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SipMediaApplications {
			app := &resp.SipMediaApplications[i]
			resources = append(resources, &ChimeSDKVoiceSIPMediaApplication{
				svc:       svc,
				ID:        app.SipMediaApplicationId,
				ARN:       app.SipMediaApplicationArn,
				Name:      app.Name,
				AwsRegion: app.AwsRegion,
				CreatedAt: app.CreatedTimestamp,
			})
		}
	}

	return resources, nil
}

type ChimeSDKVoiceSIPMediaApplication struct {
	svc       ChimeSDKVoiceSIPMediaApplicationClient
	ID        *string
	ARN       *string
	Name      *string
	AwsRegion *string
	CreatedAt *time.Time
}

func (r *ChimeSDKVoiceSIPMediaApplication) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSipMediaApplication(ctx, &chimesdkvoice.DeleteSipMediaApplicationInput{
		SipMediaApplicationId: r.ID,
	})
	return err
}

func (r *ChimeSDKVoiceSIPMediaApplication) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKVoiceSIPMediaApplication) String() string {
	return *r.Name
}
