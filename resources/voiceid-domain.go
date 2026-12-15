package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/voiceid"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const VoiceIDDomainResource = "VoiceIDDomain"

// VoiceIDDomainClient is the subset of the Amazon Connect Voice ID API used by the domain lister and
// resource.
type VoiceIDDomainClient interface {
	ListDomains(ctx context.Context, params *voiceid.ListDomainsInput,
		optFns ...func(*voiceid.Options)) (*voiceid.ListDomainsOutput, error)
	DeleteDomain(ctx context.Context, params *voiceid.DeleteDomainInput,
		optFns ...func(*voiceid.Options)) (*voiceid.DeleteDomainOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VoiceIDDomainResource,
		Scope:    nuke.Account,
		Resource: &VoiceIDDomain{},
		Lister:   &VoiceIDDomainLister{},
	})
}

type VoiceIDDomainLister struct {
	mockSvc VoiceIDDomainClient
}

// List returns every Voice ID domain. Speakers, fraudsters and watchlists belong to a domain and
// are deleted together with it.
func (l *VoiceIDDomainLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VoiceIDDomainClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = voiceid.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := voiceid.NewListDomainsPaginator(svc, &voiceid.ListDomainsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DomainSummaries {
			domain := &resp.DomainSummaries[i]
			resources = append(resources, &VoiceIDDomain{
				svc:       svc,
				ID:        domain.DomainId,
				ARN:       domain.Arn,
				Name:      domain.Name,
				Status:    string(domain.DomainStatus),
				CreatedAt: domain.CreatedAt,
			})
		}
	}

	return resources, nil
}

type VoiceIDDomain struct {
	svc       VoiceIDDomainClient
	ID        *string
	ARN       *string
	Name      *string
	Status    string
	CreatedAt *time.Time
}

func (r *VoiceIDDomain) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDomain(ctx, &voiceid.DeleteDomainInput{
		DomainId: r.ID,
	})
	return err
}

func (r *VoiceIDDomain) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VoiceIDDomain) String() string {
	return *r.Name
}
