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

const AuditManagerFrameworkResource = "AuditManagerFramework"

// AuditManagerFrameworkClient is the subset of the Audit Manager API used by the framework
// lister and resource, so both can be exercised with a mock.
type AuditManagerFrameworkClient interface {
	auditManagerStatusClient
	ListAssessmentFrameworks(ctx context.Context, params *auditmanager.ListAssessmentFrameworksInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.ListAssessmentFrameworksOutput, error)
	DeleteAssessmentFramework(ctx context.Context, params *auditmanager.DeleteAssessmentFrameworkInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.DeleteAssessmentFrameworkOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     AuditManagerFrameworkResource,
		Scope:    nuke.Account,
		Resource: &AuditManagerFramework{},
		Lister:   &AuditManagerFrameworkLister{},
		// A custom framework cannot be deleted while an assessment still uses it.
		DependsOn: []string{
			AuditManagerAssessmentResource,
		},
	})
}

type AuditManagerFrameworkLister struct {
	mockSvc AuditManagerFrameworkClient
}

func (l *AuditManagerFrameworkLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc AuditManagerFrameworkClient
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

	// Only custom frameworks are listed; standard frameworks are provided by AWS and cannot be deleted.
	paginator := auditmanager.NewListAssessmentFrameworksPaginator(svc, &auditmanager.ListAssessmentFrameworksInput{
		FrameworkType: auditmanagertypes.FrameworkTypeCustom,
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.FrameworkMetadataList {
			item := &resp.FrameworkMetadataList[i]
			resources = append(resources, &AuditManagerFramework{
				svc:            svc,
				ID:             item.Id,
				Name:           item.Name,
				ARN:            item.Arn,
				Type:           string(item.Type),
				ComplianceType: item.ComplianceType,
				CreatedAt:      item.CreatedAt,
				LastUpdatedAt:  item.LastUpdatedAt,
			})
		}
	}

	return resources, nil
}

type AuditManagerFramework struct {
	svc            AuditManagerFrameworkClient
	ID             *string
	Name           *string
	ARN            *string
	Type           string
	ComplianceType *string
	CreatedAt      *time.Time
	LastUpdatedAt  *time.Time
}

func (r *AuditManagerFramework) Filter() error {
	if r.Type != string(auditmanagertypes.FrameworkTypeCustom) {
		return fmt.Errorf("cannot delete standard framework")
	}
	return nil
}

func (r *AuditManagerFramework) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAssessmentFramework(ctx, &auditmanager.DeleteAssessmentFrameworkInput{
		FrameworkId: r.ID,
	})
	return err
}

func (r *AuditManagerFramework) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *AuditManagerFramework) String() string {
	return *r.Name
}
