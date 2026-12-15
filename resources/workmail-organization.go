package resources

import (
	"context"
	"errors"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/workmail"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	libsettings "github.com/ekristen/libnuke/pkg/settings"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WorkMailOrganizationResource = "WorkMailOrganization"

// Organization states, compared in lower case. The API returns the state as free text rather than
// an enum.
const (
	workMailOrganizationStateDeleted  = "deleted"
	workMailOrganizationStateDeleting = "deleting"
)

// WorkMailOrganizationClient is the subset of the Amazon WorkMail API used by the organization
// lister and resource.
type WorkMailOrganizationClient interface {
	ListOrganizations(ctx context.Context, params *workmail.ListOrganizationsInput,
		optFns ...func(*workmail.Options)) (*workmail.ListOrganizationsOutput, error)
	DeleteOrganization(ctx context.Context, params *workmail.DeleteOrganizationInput,
		optFns ...func(*workmail.Options)) (*workmail.DeleteOrganizationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkMailOrganizationResource,
		Scope:    nuke.Account,
		Resource: &WorkMailOrganization{},
		Lister:   &WorkMailOrganizationLister{},
		Settings: []string{
			"DeleteDirectory",
		},
	})
}

type WorkMailOrganizationLister struct {
	mockSvc WorkMailOrganizationClient
}

// List returns every WorkMail organization. Users, groups, resources, mail domains and rules belong
// to an organization and are deleted together with it.
func (l *WorkMailOrganizationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc WorkMailOrganizationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = workmail.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := workmail.NewListOrganizationsPaginator(svc, &workmail.ListOrganizationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.OrganizationSummaries {
			org := &resp.OrganizationSummaries[i]
			resources = append(resources, &WorkMailOrganization{
				svc:               svc,
				ID:                org.OrganizationId,
				Alias:             org.Alias,
				DefaultMailDomain: org.DefaultMailDomain,
				State:             org.State,
			})
		}
	}

	return resources, nil
}

type WorkMailOrganization struct {
	svc               WorkMailOrganizationClient
	settings          *libsettings.Setting
	ID                *string
	Alias             *string
	DefaultMailDomain *string
	State             *string
}

func (r *WorkMailOrganization) Settings(setting *libsettings.Setting) {
	r.settings = setting
}

func (r *WorkMailOrganization) Filter() error {
	if r.State == nil {
		return nil
	}
	if state := strings.ToLower(*r.State); state == workMailOrganizationStateDeleted ||
		state == workMailOrganizationStateDeleting {
		return errors.New("organization is already deleted or being deleted")
	}
	return nil
}

// Remove deletes the organization. ForceDelete is set so that an organization that still has
// enabled users can be removed.
//
// The directory behind the organization is kept unless the DeleteDirectory setting is enabled,
// because it may be an existing AWS Managed Microsoft AD or AD Connector directory that is shared
// with other workloads. A directory that WorkMail created for the organization is left as a
// Directory Service directory and can be removed by the DirectoryServiceDirectory handler.
func (r *WorkMailOrganization) Remove(ctx context.Context) error {
	deleteDirectory := r.settings != nil && r.settings.GetBool("DeleteDirectory")

	_, err := r.svc.DeleteOrganization(ctx, &workmail.DeleteOrganizationInput{
		OrganizationId:  r.ID,
		DeleteDirectory: deleteDirectory,
		ForceDelete:     true,
	})
	return err
}

func (r *WorkMailOrganization) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkMailOrganization) String() string {
	if r.Alias != nil && *r.Alias != "" {
		return *r.Alias
	}
	return *r.ID
}
