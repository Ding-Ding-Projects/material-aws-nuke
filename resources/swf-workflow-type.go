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

const SWFWorkflowTypeResource = "SWFWorkflowType"

func init() {
	registry.Register(&registry.Registration{
		Name:     SWFWorkflowTypeResource,
		Scope:    nuke.Account,
		Resource: &SWFWorkflowType{},
		Lister:   &SWFWorkflowTypeLister{},
	})
}

type SWFWorkflowTypeLister struct {
	mockSvc SWFClient
}

// List returns the registered and deprecated workflow types of every registered and deprecated domain.
func (l *SWFWorkflowTypeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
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
			paginator := swf.NewListWorkflowTypesPaginator(svc, &swf.ListWorkflowTypesInput{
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
					if info.WorkflowType == nil {
						continue
					}

					resources = append(resources, &SWFWorkflowType{
						svc:             svc,
						Domain:          domain,
						Name:            info.WorkflowType.Name,
						Version:         info.WorkflowType.Version,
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

type SWFWorkflowType struct {
	svc             SWFClient
	Domain          *string
	Name            *string
	Version         *string
	Status          string
	CreationDate    *time.Time
	DeprecationDate *time.Time
}

// Remove deletes the workflow type. SWF only deletes deprecated types, so a registered type is
// deprecated first.
func (r *SWFWorkflowType) Remove(ctx context.Context) error {
	workflowType := &swftypes.WorkflowType{
		Name:    r.Name,
		Version: r.Version,
	}

	if r.Status == string(swftypes.RegistrationStatusRegistered) {
		if _, err := r.svc.DeprecateWorkflowType(ctx, &swf.DeprecateWorkflowTypeInput{
			Domain:       r.Domain,
			WorkflowType: workflowType,
		}); err != nil {
			return err
		}
		r.Status = string(swftypes.RegistrationStatusDeprecated)
	}

	_, err := r.svc.DeleteWorkflowType(ctx, &swf.DeleteWorkflowTypeInput{
		Domain:       r.Domain,
		WorkflowType: workflowType,
	})
	return err
}

func (r *SWFWorkflowType) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SWFWorkflowType) String() string {
	return *r.Domain + "/" + *r.Name + ":" + *r.Version
}
