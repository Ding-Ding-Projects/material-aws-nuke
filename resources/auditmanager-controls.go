package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/auditmanager"
	auditmanagertypes "github.com/aws/aws-sdk-go-v2/service/auditmanager/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const AuditManagerControlResource = "AuditManagerControl"

// AuditManagerControlClient is the subset of the Audit Manager API used by the control
// lister and resource, so both can be exercised with a mock.
type AuditManagerControlClient interface {
	auditManagerStatusClient
	ListControls(ctx context.Context, params *auditmanager.ListControlsInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.ListControlsOutput, error)
	DeleteControl(ctx context.Context, params *auditmanager.DeleteControlInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.DeleteControlOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     AuditManagerControlResource,
		Scope:    nuke.Account,
		Resource: &AuditManagerControl{},
		Lister:   &AuditManagerControlLister{},
		// A custom control cannot be deleted while a custom framework still references it.
		DependsOn: []string{
			AuditManagerFrameworkResource,
		},
	})
}

type AuditManagerControlLister struct {
	mockSvc AuditManagerControlClient
}

func (l *AuditManagerControlLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc AuditManagerControlClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = auditmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	active, err := auditManagerIsActive(ctx, svc)
	if err != nil || !active {
		return resources, err
	}

	// Only custom controls are listed; standard and core controls are provided by AWS.
	paginator := auditmanager.NewListControlsPaginator(svc, &auditmanager.ListControlsInput{
		ControlType: auditmanagertypes.ControlTypeCustom,
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ControlMetadataList {
			item := &resp.ControlMetadataList[i]
			resources = append(resources, &AuditManagerControl{
				svc:            svc,
				ID:             item.Id,
				Name:           item.Name,
				ARN:            item.Arn,
				Type:           string(auditmanagertypes.ControlTypeCustom),
				ControlSources: item.ControlSources,
				CreatedAt:      item.CreatedAt,
				LastUpdatedAt:  item.LastUpdatedAt,
			})
		}
	}

	return resources, nil
}

type AuditManagerControl struct {
	svc            AuditManagerControlClient
	ID             *string
	Name           *string
	ARN            *string
	Type           string
	ControlSources *string
	CreatedAt      *time.Time
	LastUpdatedAt  *time.Time
}

func (r *AuditManagerControl) Filter() error {
	if r.Type != string(auditmanagertypes.ControlTypeCustom) {
		return fmt.Errorf("cannot delete %s control", r.Type)
	}
	return nil
}

func (r *AuditManagerControl) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteControl(ctx, &auditmanager.DeleteControlInput{
		ControlId: r.ID,
	})
	return err
}

func (r *AuditManagerControl) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *AuditManagerControl) String() string {
	return *r.Name
}
