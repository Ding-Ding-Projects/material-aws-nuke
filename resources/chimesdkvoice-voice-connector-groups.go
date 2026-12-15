package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	chimesdkvoicetypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKVoiceConnectorGroupResource = "ChimeSDKVoiceConnectorGroup"

// ChimeSDKVoiceConnectorGroupClient is the subset of the Chime SDK Voice API used by the Voice
// Connector group lister and resource, so both can be exercised with a mock.
type ChimeSDKVoiceConnectorGroupClient interface {
	ListVoiceConnectorGroups(ctx context.Context, params *chimesdkvoice.ListVoiceConnectorGroupsInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListVoiceConnectorGroupsOutput, error)
	UpdateVoiceConnectorGroup(ctx context.Context, params *chimesdkvoice.UpdateVoiceConnectorGroupInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.UpdateVoiceConnectorGroupOutput, error)
	DeleteVoiceConnectorGroup(ctx context.Context, params *chimesdkvoice.DeleteVoiceConnectorGroupInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteVoiceConnectorGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKVoiceConnectorGroupResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKVoiceConnectorGroup{},
		Lister:   &ChimeSDKVoiceConnectorGroupLister{},
		// Phone numbers associated with the group must be disassociated first; the phone number
		// resource does that before it releases the number.
		DependsOn: []string{
			ChimeSDKVoicePhoneNumberResource,
		},
	})
}

type ChimeSDKVoiceConnectorGroupLister struct {
	mockSvc ChimeSDKVoiceConnectorGroupClient
}

func (l *ChimeSDKVoiceConnectorGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKVoiceConnectorGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkvoice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkvoice.NewListVoiceConnectorGroupsPaginator(svc, &chimesdkvoice.ListVoiceConnectorGroupsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.VoiceConnectorGroups {
			group := &resp.VoiceConnectorGroups[i]
			resources = append(resources, &ChimeSDKVoiceConnectorGroup{
				svc:                 svc,
				ID:                  group.VoiceConnectorGroupId,
				ARN:                 group.VoiceConnectorGroupArn,
				Name:                group.Name,
				VoiceConnectorCount: len(group.VoiceConnectorItems),
				CreatedAt:           group.CreatedTimestamp,
			})
		}
	}

	return resources, nil
}

type ChimeSDKVoiceConnectorGroup struct {
	svc                 ChimeSDKVoiceConnectorGroupClient
	ID                  *string
	ARN                 *string
	Name                *string
	VoiceConnectorCount int
	CreatedAt           *time.Time
}

// Remove first empties the group of its Voice Connectors, because AWS refuses to delete a group that
// still has Voice Connector items. The Voice Connectors themselves are left in place.
func (r *ChimeSDKVoiceConnectorGroup) Remove(ctx context.Context) error {
	if r.VoiceConnectorCount > 0 {
		if _, err := r.svc.UpdateVoiceConnectorGroup(ctx, &chimesdkvoice.UpdateVoiceConnectorGroupInput{
			VoiceConnectorGroupId: r.ID,
			Name:                  r.Name,
			VoiceConnectorItems:   []chimesdkvoicetypes.VoiceConnectorItem{},
		}); err != nil {
			return err
		}
		r.VoiceConnectorCount = 0
	}

	_, err := r.svc.DeleteVoiceConnectorGroup(ctx, &chimesdkvoice.DeleteVoiceConnectorGroupInput{
		VoiceConnectorGroupId: r.ID,
	})
	return err
}

func (r *ChimeSDKVoiceConnectorGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKVoiceConnectorGroup) String() string {
	return *r.Name
}
