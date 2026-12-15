package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securitylake"
	securitylaketypes "github.com/aws/aws-sdk-go-v2/service/securitylake/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SecurityLakeCustomLogSourceResource = "SecurityLakeCustomLogSource"

func init() {
	registry.Register(&registry.Registration{
		Name:     SecurityLakeCustomLogSourceResource,
		Scope:    nuke.Account,
		Resource: &SecurityLakeCustomLogSource{},
		Lister:   &SecurityLakeCustomLogSourceLister{},
	})
}

type SecurityLakeCustomLogSourceLister struct {
	mockSvc SecurityLakeClient
}

// List returns the custom log sources registered for this account in the scanned Region. AWS
// native log sources are switched off when the data lake itself is deleted, so they are not listed.
func (l *SecurityLakeCustomLogSourceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSecurityLakeClient(l.mockSvc, opts)

	var resources []resource.Resource

	params := &securitylake.ListLogSourcesInput{
		MaxResults: aws.Int32(100),
		Regions:    []string{opts.Region.Name},
	}
	if opts.AccountID != nil {
		params.Accounts = []string{*opts.AccountID}
	}

	paginator := securitylake.NewListLogSourcesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, logSource := range resp.Sources {
			for _, source := range logSource.Sources {
				custom, ok := source.(*securitylaketypes.LogSourceResourceMemberCustomLogSource)
				if !ok {
					continue
				}

				var providerRoleARN, providerLocation *string
				if custom.Value.Provider != nil {
					providerRoleARN = custom.Value.Provider.RoleArn
					providerLocation = custom.Value.Provider.Location
				}

				resources = append(resources, &SecurityLakeCustomLogSource{
					svc:              svc,
					Name:             custom.Value.SourceName,
					Version:          custom.Value.SourceVersion,
					ProviderRoleARN:  providerRoleARN,
					ProviderLocation: providerLocation,
				})
			}
		}
	}

	return resources, nil
}

type SecurityLakeCustomLogSource struct {
	svc              SecurityLakeClient
	Name             *string
	Version          *string
	ProviderRoleARN  *string
	ProviderLocation *string
}

func (r *SecurityLakeCustomLogSource) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCustomLogSource(ctx, &securitylake.DeleteCustomLogSourceInput{
		SourceName:    r.Name,
		SourceVersion: r.Version,
	})
	return err
}

func (r *SecurityLakeCustomLogSource) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SecurityLakeCustomLogSource) String() string {
	return *r.Name
}
