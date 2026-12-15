package resources

import (
	"context"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	libsettings "github.com/ekristen/libnuke/pkg/settings"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WellArchitectedAgentProfileResource = "WellArchitectedAgentProfile"

func init() {
	registry.Register(&registry.Registration{
		Name:     WellArchitectedAgentProfileResource,
		Scope:    nuke.Account,
		Resource: &WellArchitectedAgentProfile{},
		Lister:   &WellArchitectedAgentProfileLister{},
		Settings: []string{
			"DisableDeletionProtection",
		},
	})
}

type WellArchitectedAgentProfileLister struct {
	mockSvc WellArchitectedClient
}

// List returns the optimization (agent) profiles. Contexts and goals belong to a profile and are
// deleted together with it.
func (l *WellArchitectedAgentProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWellArchitectedClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := wellarchitected.NewListAgentProfilesPaginator(svc, &wellarchitected.ListAgentProfilesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			profile := &resp.Items[i]
			resources = append(resources, &WellArchitectedAgentProfile{
				svc:                svc,
				ARN:                profile.Arn,
				Name:               profile.Name,
				DisplayName:        profile.DisplayName,
				ProfileType:        string(profile.ProfileType),
				DeletionProtection: profile.DeletionProtection,
				CreatedAt:          profile.CreatedAt,
				LastModifiedAt:     profile.LastModifiedAt,
			})
		}
	}

	return resources, nil
}

type WellArchitectedAgentProfile struct {
	svc                WellArchitectedClient
	settings           *libsettings.Setting
	ARN                *string
	Name               *string
	DisplayName        *string
	ProfileType        string
	DeletionProtection *bool
	CreatedAt          *time.Time
	LastModifiedAt     *time.Time
}

func (r *WellArchitectedAgentProfile) Settings(setting *libsettings.Setting) {
	r.settings = setting
}

// Remove deletes the profile. When deletion protection is on and the DisableDeletionProtection
// setting is enabled, protection is switched off first; otherwise the service rejects the deletion.
func (r *WellArchitectedAgentProfile) Remove(ctx context.Context) error {
	if ptr.ToBool(r.DeletionProtection) && r.settings != nil && r.settings.GetBool("DisableDeletionProtection") {
		if _, err := r.svc.UpdateAgentProfile(ctx, &wellarchitected.UpdateAgentProfileInput{
			ProfileArn:         r.ARN,
			DeletionProtection: aws.Bool(false),
		}); err != nil {
			return err
		}
	}

	_, err := r.svc.DeleteAgentProfile(ctx, &wellarchitected.DeleteAgentProfileInput{
		ProfileArn: r.ARN,
	})
	return err
}

func (r *WellArchitectedAgentProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WellArchitectedAgentProfile) String() string {
	return *r.Name
}
