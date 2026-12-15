package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mailmanager"
	mailmanagertypes "github.com/aws/aws-sdk-go-v2/service/mailmanager/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MailManagerArchiveResource = "MailManagerArchive"

// MailManagerArchiveClient is the interface for the mailmanager operations
// that the MailManagerArchive lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerArchiveClient interface {
	ListArchives(ctx context.Context,
		params *mailmanager.ListArchivesInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListArchivesOutput, error)
	DeleteArchive(ctx context.Context,
		params *mailmanager.DeleteArchiveInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteArchiveOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerArchiveResource,
		Scope:    nuke.Account,
		Resource: &MailManagerArchive{},
		Lister:   &MailManagerArchiveLister{},
	})
}

type MailManagerArchiveLister struct {
	mockSvc MailManagerArchiveClient
}

func (l *MailManagerArchiveLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerArchiveClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListArchivesPaginator(svc, &mailmanager.ListArchivesInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Archives {
			item := &resp.Archives[i]
			newResource := &MailManagerArchive{
				svc:           svc,
				ID:            item.ArchiveId,
				Name:          item.ArchiveName,
				State:         string(item.ArchiveState),
				LastUpdatedAt: item.LastUpdatedTimestamp,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MailManagerArchive struct {
	svc           MailManagerArchiveClient
	ID            *string
	Name          *string
	State         string
	LastUpdatedAt *time.Time
}

func (r *MailManagerArchive) Filter() error {
	if r.State == string(mailmanagertypes.ArchiveStatePendingDeletion) {
		return fmt.Errorf("archive is already pending deletion")
	}

	return nil
}

func (r *MailManagerArchive) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteArchive(ctx, &mailmanager.DeleteArchiveInput{
		ArchiveId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerArchive) DependsOn() []string {
	return []string{
		MailManagerRuleSetResource,
	}
}

func (r *MailManagerArchive) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerArchive) String() string {
	return ptr.ToString(r.Name)
}
