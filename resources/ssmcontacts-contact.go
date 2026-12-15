package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssmcontacts"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SSMContactsContactResource = "SSMContactsContact"

// SSMContactsClient is the subset of the Incident Manager Contacts API used by the contact and
// rotation handlers.
type SSMContactsClient interface {
	ListContacts(ctx context.Context, params *ssmcontacts.ListContactsInput,
		optFns ...func(*ssmcontacts.Options)) (*ssmcontacts.ListContactsOutput, error)
	DeleteContact(ctx context.Context, params *ssmcontacts.DeleteContactInput,
		optFns ...func(*ssmcontacts.Options)) (*ssmcontacts.DeleteContactOutput, error)
	ListRotations(ctx context.Context, params *ssmcontacts.ListRotationsInput,
		optFns ...func(*ssmcontacts.Options)) (*ssmcontacts.ListRotationsOutput, error)
	DeleteRotation(ctx context.Context, params *ssmcontacts.DeleteRotationInput,
		optFns ...func(*ssmcontacts.Options)) (*ssmcontacts.DeleteRotationOutput, error)
}

// newSSMContactsClient returns the mock when one is set, otherwise a real client.
func newSSMContactsClient(mockSvc SSMContactsClient, opts *nuke.ListerOpts) SSMContactsClient {
	if mockSvc != nil {
		return mockSvc
	}
	return ssmcontacts.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SSMContactsContactResource,
		Scope:    nuke.Account,
		Resource: &SSMContactsContact{},
		Lister:   &SSMContactsContactLister{},
		// Rotations and response plans refer to contacts, so they are removed first.
		DependsOn: []string{
			SSMContactsRotationResource,
			SSMIncidentsResponsePlanResource,
		},
	})
}

type SSMContactsContactLister struct {
	mockSvc SSMContactsClient
}

// List returns every contact: personal contacts, escalation plans and on-call schedules. Contact
// channels belong to a contact and are deleted together with it.
func (l *SSMContactsContactLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSSMContactsClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := ssmcontacts.NewListContactsPaginator(svc, &ssmcontacts.ListContactsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Contacts {
			contact := &resp.Contacts[i]
			resources = append(resources, &SSMContactsContact{
				svc:         svc,
				ARN:         contact.ContactArn,
				Alias:       contact.Alias,
				DisplayName: contact.DisplayName,
				Type:        string(contact.Type),
			})
		}
	}

	return resources, nil
}

type SSMContactsContact struct {
	svc         SSMContactsClient
	ARN         *string
	Alias       *string
	DisplayName *string
	Type        string
}

func (r *SSMContactsContact) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteContact(ctx, &ssmcontacts.DeleteContactInput{
		ContactId: r.ARN,
	})
	return err
}

func (r *SSMContactsContact) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SSMContactsContact) String() string {
	return *r.Alias
}
