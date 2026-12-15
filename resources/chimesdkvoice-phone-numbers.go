package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	chimesdkvoicetypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKVoicePhoneNumberResource = "ChimeSDKVoicePhoneNumber"

// ChimeSDKVoicePhoneNumberClient is the subset of the Chime SDK Voice API used by the phone number
// lister and resource, so both can be exercised with a mock.
type ChimeSDKVoicePhoneNumberClient interface {
	ListPhoneNumbers(ctx context.Context, params *chimesdkvoice.ListPhoneNumbersInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListPhoneNumbersOutput, error)
	DisassociatePhoneNumbersFromVoiceConnector(ctx context.Context,
		params *chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorOutput, error)
	DisassociatePhoneNumbersFromVoiceConnectorGroup(ctx context.Context,
		params *chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupOutput, error)
	DeletePhoneNumber(ctx context.Context, params *chimesdkvoice.DeletePhoneNumberInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeletePhoneNumberOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKVoicePhoneNumberResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKVoicePhoneNumber{},
		Lister:   &ChimeSDKVoicePhoneNumberLister{},
		// SIP rules can be triggered by a phone number, so they are removed first.
		DependsOn: []string{
			ChimeSDKVoiceSIPRuleResource,
		},
	})
}

// ChimeSDKVoicePhoneNumberLister lists phone numbers provisioned for Chime SDK Voice. Removing a phone
// number releases it: DeletePhoneNumber moves the number into a deletion queue, where AWS keeps it for
// seven days before releasing it permanently. While queued it is listed with a DeleteInProgress status.
type ChimeSDKVoicePhoneNumberLister struct {
	mockSvc ChimeSDKVoicePhoneNumberClient
}

func (l *ChimeSDKVoicePhoneNumberLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKVoicePhoneNumberClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkvoice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkvoice.NewListPhoneNumbersPaginator(svc, &chimesdkvoice.ListPhoneNumbersInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.PhoneNumbers {
			number := &resp.PhoneNumbers[i]
			resources = append(resources, &ChimeSDKVoicePhoneNumber{
				svc:          svc,
				ID:           number.PhoneNumberId,
				E164Number:   number.E164PhoneNumber,
				Name:         number.Name,
				Country:      number.Country,
				Type:         string(number.Type),
				ProductType:  string(number.ProductType),
				Status:       string(number.Status),
				CreatedAt:    number.CreatedTimestamp,
				associations: number.Associations,
			})
		}
	}

	return resources, nil
}

type ChimeSDKVoicePhoneNumber struct {
	svc          ChimeSDKVoicePhoneNumberClient
	ID           *string
	E164Number   *string
	Name         *string
	Country      *string
	Type         string
	ProductType  string
	Status       string
	CreatedAt    *time.Time
	associations []chimesdkvoicetypes.PhoneNumberAssociation
}

func (r *ChimeSDKVoicePhoneNumber) Filter() error {
	switch chimesdkvoicetypes.PhoneNumberStatus(r.Status) {
	case chimesdkvoicetypes.PhoneNumberStatusDeleteInProgress, chimesdkvoicetypes.PhoneNumberStatusReleaseInProgress:
		return fmt.Errorf("already being released")
	case chimesdkvoicetypes.PhoneNumberStatusAcquireInProgress, chimesdkvoicetypes.PhoneNumberStatusPortinInProgress,
		chimesdkvoicetypes.PhoneNumberStatusPortinCancelRequested, chimesdkvoicetypes.PhoneNumberStatusCancelled:
		return fmt.Errorf("phone number is not provisioned to the account")
	}
	return nil
}

// Remove disassociates the phone number from any Voice Connector or Voice Connector group, which AWS
// requires before a number can be deleted, and then moves it into the deletion queue.
func (r *ChimeSDKVoicePhoneNumber) Remove(ctx context.Context) error {
	for _, association := range r.associations {
		if association.Value == nil {
			continue
		}

		switch association.Name {
		case chimesdkvoicetypes.PhoneNumberAssociationNameVoiceConnectorId:
			resp, err := r.svc.DisassociatePhoneNumbersFromVoiceConnector(ctx,
				&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorInput{
					VoiceConnectorId: association.Value,
					E164PhoneNumbers: []string{*r.E164Number},
				})
			if err != nil {
				return err
			}
			if err := chimeSDKVoicePhoneNumberError(resp.PhoneNumberErrors); err != nil {
				return err
			}
		case chimesdkvoicetypes.PhoneNumberAssociationNameVoiceConnectorGroupId:
			resp, err := r.svc.DisassociatePhoneNumbersFromVoiceConnectorGroup(ctx,
				&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupInput{
					VoiceConnectorGroupId: association.Value,
					E164PhoneNumbers:      []string{*r.E164Number},
				})
			if err != nil {
				return err
			}
			if err := chimeSDKVoicePhoneNumberError(resp.PhoneNumberErrors); err != nil {
				return err
			}
		}
	}

	_, err := r.svc.DeletePhoneNumber(ctx, &chimesdkvoice.DeletePhoneNumberInput{
		PhoneNumberId: r.ID,
	})
	return err
}

// chimeSDKVoicePhoneNumberError turns the per-number errors of a batch disassociate call into an error.
func chimeSDKVoicePhoneNumberError(errs []chimesdkvoicetypes.PhoneNumberError) error {
	if len(errs) == 0 {
		return nil
	}

	msg := ""
	if errs[0].ErrorMessage != nil {
		msg = *errs[0].ErrorMessage
	}
	return fmt.Errorf("unable to disassociate phone number: %s %s", errs[0].ErrorCode, msg)
}

func (r *ChimeSDKVoicePhoneNumber) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKVoicePhoneNumber) String() string {
	return *r.E164Number
}
