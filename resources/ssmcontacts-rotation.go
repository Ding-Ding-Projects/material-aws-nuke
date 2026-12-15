package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ssmcontacts"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SSMContactsRotationResource = "SSMContactsRotation"

func init() {
	registry.Register(&registry.Registration{
		Name:     SSMContactsRotationResource,
		Scope:    nuke.Account,
		Resource: &SSMContactsRotation{},
		Lister:   &SSMContactsRotationLister{},
	})
}

type SSMContactsRotationLister struct {
	mockSvc SSMContactsClient
}

func (l *SSMContactsRotationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSSMContactsClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := ssmcontacts.NewListRotationsPaginator(svc, &ssmcontacts.ListRotationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Rotations {
			rotation := &resp.Rotations[i]
			resources = append(resources, &SSMContactsRotation{
				svc:        svc,
				ARN:        rotation.RotationArn,
				Name:       rotation.Name,
				TimeZoneID: rotation.TimeZoneId,
				StartTime:  rotation.StartTime,
			})
		}
	}

	return resources, nil
}

type SSMContactsRotation struct {
	svc        SSMContactsClient
	ARN        *string
	Name       *string
	TimeZoneID *string
	StartTime  *time.Time
}

// Remove deletes the rotation. The service also removes it from every on-call schedule that uses it.
func (r *SSMContactsRotation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRotation(ctx, &ssmcontacts.DeleteRotationInput{
		RotationId: r.ARN,
	})
	return err
}

func (r *SSMContactsRotation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SSMContactsRotation) String() string {
	return *r.Name
}
