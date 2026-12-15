package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mailmanager"
	mailmanagertypes "github.com/aws/aws-sdk-go-v2/service/mailmanager/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MailManagerIngressPointResource = "MailManagerIngressPoint"

// MailManagerIngressPointClient is the interface for the mailmanager operations
// that the MailManagerIngressPoint lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerIngressPointClient interface {
	ListIngressPoints(ctx context.Context,
		params *mailmanager.ListIngressPointsInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListIngressPointsOutput, error)
	DeleteIngressPoint(ctx context.Context,
		params *mailmanager.DeleteIngressPointInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteIngressPointOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerIngressPointResource,
		Scope:    nuke.Account,
		Resource: &MailManagerIngressPoint{},
		Lister:   &MailManagerIngressPointLister{},
	})
}

type MailManagerIngressPointLister struct {
	mockSvc MailManagerIngressPointClient
}

func (l *MailManagerIngressPointLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerIngressPointClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListIngressPointsPaginator(svc, &mailmanager.ListIngressPointsInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.IngressPoints {
			item := &resp.IngressPoints[i]
			newResource := &MailManagerIngressPoint{
				svc:             svc,
				ID:              item.IngressPointId,
				Name:            item.IngressPointName,
				Status:          string(item.Status),
				Type:            string(item.Type),
				RuleSetID:       item.RuleSetId,
				TrafficPolicyID: item.TrafficPolicyId,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MailManagerIngressPoint struct {
	svc             MailManagerIngressPointClient
	ID              *string
	Name            *string
	Status          string
	Type            string
	RuleSetID       *string
	TrafficPolicyID *string
}

func (r *MailManagerIngressPoint) Filter() error {
	if r.Status == string(mailmanagertypes.IngressPointStatusDeprovisioning) {
		return fmt.Errorf("ingress point is already being deleted")
	}

	return nil
}

func (r *MailManagerIngressPoint) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIngressPoint(ctx, &mailmanager.DeleteIngressPointInput{
		IngressPointId: r.ID,
	})
	return err
}

func (r *MailManagerIngressPoint) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerIngressPoint) String() string {
	return ptr.ToString(r.Name)
}
