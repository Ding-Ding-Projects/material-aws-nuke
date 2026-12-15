package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LookoutEquipmentLabelGroupResource = "LookoutEquipmentLabelGroup"

// LookoutEquipmentLabelGroupClient is the interface for the lookoutequipment operations used by the
// LookoutEquipmentLabelGroup lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LookoutEquipmentLabelGroupClient interface {
	ListLabelGroups(ctx context.Context, params *lookoutequipment.ListLabelGroupsInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.ListLabelGroupsOutput, error)
	DeleteLabelGroup(ctx context.Context, params *lookoutequipment.DeleteLabelGroupInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.DeleteLabelGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LookoutEquipmentLabelGroupResource,
		Scope:    nuke.Account,
		Resource: &LookoutEquipmentLabelGroup{},
		Lister:   &LookoutEquipmentLabelGroupLister{},
		DependsOn: []string{
			LookoutEquipmentModelResource,
		},
	})
}

type LookoutEquipmentLabelGroupLister struct {
	mockSvc LookoutEquipmentLabelGroupClient
}

func (l *LookoutEquipmentLabelGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LookoutEquipmentLabelGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lookoutequipment.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lookoutequipment.ListLabelGroupsInput{}

	paginator := lookoutequipment.NewListLabelGroupsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.LabelGroupSummaries {
			item := &resp.LabelGroupSummaries[i]
			resources = append(resources, &LookoutEquipmentLabelGroup{
				svc:       svc,
				Name:      item.LabelGroupName,
				ARN:       item.LabelGroupArn,
				CreatedAt: item.CreatedAt,
				UpdatedAt: item.UpdatedAt,
			})
		}
	}

	return resources, nil
}

type LookoutEquipmentLabelGroup struct {
	svc       LookoutEquipmentLabelGroupClient
	Name      *string
	ARN       *string
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

func (r *LookoutEquipmentLabelGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLabelGroup(ctx, &lookoutequipment.DeleteLabelGroupInput{
		LabelGroupName: r.Name,
	})
	return err
}

func (r *LookoutEquipmentLabelGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LookoutEquipmentLabelGroup) String() string {
	return *r.Name
}
