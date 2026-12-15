package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/auditmanager"
	auditmanagertypes "github.com/aws/aws-sdk-go-v2/service/auditmanager/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const AuditManagerAssessmentResource = "AuditManagerAssessment"

// auditManagerStatusClient is implemented by every Audit Manager client interface in this package.
type auditManagerStatusClient interface {
	GetAccountStatus(ctx context.Context, params *auditmanager.GetAccountStatusInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.GetAccountStatusOutput, error)
}

// auditManagerIsActive reports whether Audit Manager is set up in the region. Every other Audit Manager
// call fails with an access error until the account has been registered, so listers return nothing
// instead of an error when the service is not in use.
func auditManagerIsActive(ctx context.Context, svc auditManagerStatusClient) (bool, error) {
	resp, err := svc.GetAccountStatus(ctx, &auditmanager.GetAccountStatusInput{})
	if err != nil {
		return false, err
	}
	return resp.Status == auditmanagertypes.AccountStatusActive, nil
}

// AuditManagerAssessmentClient is the subset of the Audit Manager API used by the assessment
// lister and resource, so both can be exercised with a mock.
type AuditManagerAssessmentClient interface {
	auditManagerStatusClient
	ListAssessments(ctx context.Context, params *auditmanager.ListAssessmentsInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.ListAssessmentsOutput, error)
	DeleteAssessment(ctx context.Context, params *auditmanager.DeleteAssessmentInput,
		optFns ...func(*auditmanager.Options)) (*auditmanager.DeleteAssessmentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     AuditManagerAssessmentResource,
		Scope:    nuke.Account,
		Resource: &AuditManagerAssessment{},
		Lister:   &AuditManagerAssessmentLister{},
	})
}

type AuditManagerAssessmentLister struct {
	mockSvc AuditManagerAssessmentClient
}

func (l *AuditManagerAssessmentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc AuditManagerAssessmentClient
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

	paginator := auditmanager.NewListAssessmentsPaginator(svc, &auditmanager.ListAssessmentsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AssessmentMetadata {
			item := &resp.AssessmentMetadata[i]
			resources = append(resources, &AuditManagerAssessment{
				svc:            svc,
				ID:             item.Id,
				Name:           item.Name,
				ComplianceType: item.ComplianceType,
				Status:         string(item.Status),
				CreationTime:   item.CreationTime,
				LastUpdated:    item.LastUpdated,
			})
		}
	}

	return resources, nil
}

type AuditManagerAssessment struct {
	svc            AuditManagerAssessmentClient
	ID             *string
	Name           *string
	ComplianceType *string
	Status         string
	CreationTime   *time.Time
	LastUpdated    *time.Time
}

func (r *AuditManagerAssessment) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAssessment(ctx, &auditmanager.DeleteAssessmentInput{
		AssessmentId: r.ID,
	})
	return err
}

func (r *AuditManagerAssessment) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *AuditManagerAssessment) String() string {
	return *r.Name
}
