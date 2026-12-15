package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DeadlineStorageProfileResource = "DeadlineStorageProfile"

// DeadlineStorageProfileClient is the interface for the deadline operations used by the Deadline Cloud storage
// profile lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineStorageProfileClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListStorageProfiles(ctx context.Context, params *deadline.ListStorageProfilesInput,
		optFns ...func(*deadline.Options)) (*deadline.ListStorageProfilesOutput, error)
	DeleteStorageProfile(ctx context.Context, params *deadline.DeleteStorageProfileInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteStorageProfileOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineStorageProfileResource,
		Scope:    nuke.Account,
		Resource: &DeadlineStorageProfile{},
		Lister:   &DeadlineStorageProfileLister{},
		DependsOn: []string{
			DeadlineQueueResource,
			DeadlineFleetResource,
		},
	})
}

type DeadlineStorageProfileLister struct {
	mockSvc DeadlineStorageProfileClient
}

func (l *DeadlineStorageProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineStorageProfileClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = deadline.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &deadline.ListFarmsInput{}
	parentPaginator := deadline.NewListFarmsPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.Farms {
			p := &parentPage.Farms[i]
			parents = append(parents, aws.ToString(p.FarmId))
		}
	}

	for _, parent := range parents {
		params := &deadline.ListStorageProfilesInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListStorageProfilesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.StorageProfiles {
				item := &resp.StorageProfiles[i]
				resources = append(resources, &DeadlineStorageProfile{
					svc:      svc,
					ID:       item.StorageProfileId,
					FarmID:   aws.String(parent),
					Name:     item.DisplayName,
					OSFamily: string(item.OsFamily),
				})
			}
		}
	}

	return resources, nil
}

// DeadlineStorageProfile represents a Deadline Cloud storage profile.
type DeadlineStorageProfile struct {
	svc      DeadlineStorageProfileClient
	ID       *string
	FarmID   *string
	Name     *string
	OSFamily string
}

func (r *DeadlineStorageProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteStorageProfile(ctx, &deadline.DeleteStorageProfileInput{
		FarmId:           r.FarmID,
		StorageProfileId: r.ID,
	})
	return err
}

func (r *DeadlineStorageProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineStorageProfile) String() string {
	return aws.ToString(r.Name)
}
