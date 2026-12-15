package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mwaa"
	mwaatypes "github.com/aws/aws-sdk-go-v2/service/mwaa/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MWAAEnvironmentResource = "MWAAEnvironment"

// MWAAEnvironmentClient is the subset of the MWAA API used by the environment lister and resource.
type MWAAEnvironmentClient interface {
	ListEnvironments(ctx context.Context, params *mwaa.ListEnvironmentsInput,
		optFns ...func(*mwaa.Options)) (*mwaa.ListEnvironmentsOutput, error)
	GetEnvironment(ctx context.Context, params *mwaa.GetEnvironmentInput,
		optFns ...func(*mwaa.Options)) (*mwaa.GetEnvironmentOutput, error)
	DeleteEnvironment(ctx context.Context, params *mwaa.DeleteEnvironmentInput,
		optFns ...func(*mwaa.Options)) (*mwaa.DeleteEnvironmentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MWAAEnvironmentResource,
		Scope:    nuke.Account,
		Resource: &MWAAEnvironment{},
		Lister:   &MWAAEnvironmentLister{},
	})
}

type MWAAEnvironmentLister struct {
	mockSvc MWAAEnvironmentClient
}

func (l *MWAAEnvironmentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MWAAEnvironmentClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mwaa.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mwaa.NewListEnvironmentsPaginator(svc, &mwaa.ListEnvironmentsInput{
		MaxResults: aws.Int32(25),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, name := range resp.Environments {
			env := &MWAAEnvironment{
				svc:  svc,
				Name: aws.String(name),
			}

			details, err := svc.GetEnvironment(ctx, &mwaa.GetEnvironmentInput{
				Name: aws.String(name),
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to describe MWAA environment: %s", name)
			} else if details.Environment != nil {
				env.ARN = details.Environment.Arn
				env.Status = string(details.Environment.Status)
				env.AirflowVersion = details.Environment.AirflowVersion
				env.EnvironmentClass = details.Environment.EnvironmentClass
				env.CreatedAt = details.Environment.CreatedAt
				env.Tags = details.Environment.Tags
			}

			resources = append(resources, env)
		}
	}

	return resources, nil
}

type MWAAEnvironment struct {
	svc              MWAAEnvironmentClient
	Name             *string
	ARN              *string
	Status           string
	AirflowVersion   *string
	EnvironmentClass *string
	CreatedAt        *time.Time
	Tags             map[string]string
}

func (r *MWAAEnvironment) Filter() error {
	if r.Status == string(mwaatypes.EnvironmentStatusDeleting) || r.Status == string(mwaatypes.EnvironmentStatusDeleted) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *MWAAEnvironment) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEnvironment(ctx, &mwaa.DeleteEnvironmentInput{
		Name: r.Name,
	})
	return err
}

func (r *MWAAEnvironment) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MWAAEnvironment) String() string {
	return *r.Name
}
