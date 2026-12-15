package resources

import (
	"context"
	"errors"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssmincidents"
	ssmincidentstypes "github.com/aws/aws-sdk-go-v2/service/ssmincidents/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	libsettings "github.com/ekristen/libnuke/pkg/settings"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SSMIncidentsReplicationSetResource = "SSMIncidentsReplicationSet"

func init() {
	registry.Register(&registry.Registration{
		Name:     SSMIncidentsReplicationSetResource,
		Scope:    nuke.Account,
		Resource: &SSMIncidentsReplicationSet{},
		Lister:   &SSMIncidentsReplicationSetLister{},
		Settings: []string{
			"DisableDeletionProtection",
		},
		// Deleting the replication set removes all Incident Manager data, so it goes last.
		DependsOn: []string{
			SSMIncidentsResponsePlanResource,
			SSMContactsContactResource,
			SSMContactsRotationResource,
		},
	})
}

type SSMIncidentsReplicationSetLister struct {
	mockSvc SSMIncidentsClient
}

// List returns the account's replication set. Incident Manager has a single replication set per
// account that is visible from every Region it covers, so it is listed by the scan of each of those
// Regions. The first deletion moves it to DELETING, which Filter then skips.
func (l *SSMIncidentsReplicationSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSSMIncidentsClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := ssmincidents.NewListReplicationSetsPaginator(svc, &ssmincidents.ListReplicationSetsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, arn := range resp.ReplicationSetArns {
			details, err := svc.GetReplicationSet(ctx, &ssmincidents.GetReplicationSetInput{
				Arn: aws.String(arn),
			})
			if err != nil {
				return nil, err
			}

			set := details.ReplicationSet
			if set == nil {
				continue
			}

			resources = append(resources, &SSMIncidentsReplicationSet{
				svc:               svc,
				ARN:               aws.String(arn),
				Status:            string(set.Status),
				DeletionProtected: set.DeletionProtected,
				RegionCount:       aws.Int(len(set.RegionMap)),
				CreatedBy:         set.CreatedBy,
				CreatedTime:       set.CreatedTime,
			})
		}
	}

	return resources, nil
}

type SSMIncidentsReplicationSet struct {
	svc               SSMIncidentsClient
	settings          *libsettings.Setting
	ARN               *string
	Status            string
	DeletionProtected *bool
	RegionCount       *int
	CreatedBy         *string
	CreatedTime       *time.Time
}

func (r *SSMIncidentsReplicationSet) Settings(setting *libsettings.Setting) {
	r.settings = setting
}

func (r *SSMIncidentsReplicationSet) Filter() error {
	if r.Status == string(ssmincidentstypes.ReplicationSetStatusDeleting) {
		return errors.New("replication set is already being deleted")
	}
	return nil
}

// Remove deletes the replication set and with it every Region of Incident Manager data. When
// deletion protection is on and the DisableDeletionProtection setting is enabled, protection is
// switched off first; otherwise the service rejects the deletion.
func (r *SSMIncidentsReplicationSet) Remove(ctx context.Context) error {
	if ptr.ToBool(r.DeletionProtected) && r.settings != nil && r.settings.GetBool("DisableDeletionProtection") {
		if _, err := r.svc.UpdateDeletionProtection(ctx, &ssmincidents.UpdateDeletionProtectionInput{
			Arn:               r.ARN,
			DeletionProtected: aws.Bool(false),
		}); err != nil {
			return err
		}
	}

	_, err := r.svc.DeleteReplicationSet(ctx, &ssmincidents.DeleteReplicationSetInput{
		Arn: r.ARN,
	})
	return err
}

func (r *SSMIncidentsReplicationSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SSMIncidentsReplicationSet) String() string {
	return *r.ARN
}
