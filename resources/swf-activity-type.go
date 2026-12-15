package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/swf"
	swftypes "github.com/aws/aws-sdk-go-v2/service/swf/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SWFActivityTypeResource = "SWFActivityType"

func init() {
	registry.Register(&registry.Registration{
		Name:     SWFActivityTypeResource,
		Scope:    nuke.Account,
		Resource: &SWFActivityType{},
		Lister:   &SWFActivityTypeLister{},
	})
}

type SWFActivityTypeLister struct {
	mockSvc SWFClient
}

// List returns the registered and deprecated activity types of every registered and deprecated domain.
func (l *SWFActivityTypeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSWFClient(l.mockSvc, opts)

	var resources []resource.Resource

	domains, err := listAllSWFDomainNames(ctx, svc)
	if err != nil {
		return nil, err
	}

	for _, domain := range domains {
		for _, status := range []swftypes.RegistrationStatus{
			swftypes.RegistrationStatusRegistered,
			swftypes.RegistrationStatusDeprecated,
		} {
			paginator := swf.NewListActivityTypesPaginator(svc, &swf.ListActivityTypesInput{
				Domain:             domain,
				RegistrationStatus: status,
				MaximumPageSize:    swfPageSize,
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for i := range resp.TypeInfos {
					info := &resp.TypeInfos[i]
					if info.ActivityType == nil {
						continue
					}

					resources = append(resources, &SWFActivityType{
						svc:             svc,
						Domain:          domain,
						Name:            info.ActivityType.Name,
						Version:         info.ActivityType.Version,
						Status:          string(info.Status),
						CreationDate:    info.CreationDate,
						DeprecationDate: info.DeprecationDate,
					})
				}
			}
		}
	}

	return resources, nil
}

type SWFActivityType struct {
	svc             SWFClient
	Domain          *string
	Name            *string
	Version         *string
	Status          string
	CreationDate    *time.Time
	DeprecationDate *time.Time
}

// Remove deletes the activity type. SWF only deletes deprecated types, so a registered type is
// deprecated first.
func (r *SWFActivityType) Remove(ctx context.Context) error {
	activityType := &swftypes.ActivityType{
		Name:    r.Name,
		Version: r.Version,
	}

	if r.Status == string(swftypes.RegistrationStatusRegistered) {
		if _, err := r.svc.DeprecateActivityType(ctx, &swf.DeprecateActivityTypeInput{
			Domain:       r.Domain,
			ActivityType: activityType,
		}); err != nil {
			return err
		}
		r.Status = string(swftypes.RegistrationStatusDeprecated)
	}

	_, err := r.svc.DeleteActivityType(ctx, &swf.DeleteActivityTypeInput{
		Domain:       r.Domain,
		ActivityType: activityType,
	})
	return err
}

func (r *SWFActivityType) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SWFActivityType) String() string {
	return *r.Domain + "/" + *r.Name + ":" + *r.Version
}
