package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ssmcontacts"
	ssmcontactstypes "github.com/aws/aws-sdk-go-v2/service/ssmcontacts/types"
)

type mockSSMContactsClient struct {
	mock.Mock
}

func (m *mockSSMContactsClient) ListContacts(ctx context.Context, params *ssmcontacts.ListContactsInput,
	_ ...func(*ssmcontacts.Options)) (*ssmcontacts.ListContactsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmcontacts.ListContactsOutput), args.Error(1)
}

func (m *mockSSMContactsClient) DeleteContact(ctx context.Context, params *ssmcontacts.DeleteContactInput,
	_ ...func(*ssmcontacts.Options)) (*ssmcontacts.DeleteContactOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmcontacts.DeleteContactOutput), args.Error(1)
}

func (m *mockSSMContactsClient) ListRotations(ctx context.Context, params *ssmcontacts.ListRotationsInput,
	_ ...func(*ssmcontacts.Options)) (*ssmcontacts.ListRotationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmcontacts.ListRotationsOutput), args.Error(1)
}

func (m *mockSSMContactsClient) DeleteRotation(ctx context.Context, params *ssmcontacts.DeleteRotationInput,
	_ ...func(*ssmcontacts.Options)) (*ssmcontacts.DeleteRotationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ssmcontacts.DeleteRotationOutput), args.Error(1)
}

func Test_Mock_SSMContactsContact_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMContactsClient)

	mockSvc.On("ListContacts", mock.Anything,
		mock.MatchedBy(func(in *ssmcontacts.ListContactsInput) bool { return in.NextToken == nil })).
		Return(&ssmcontacts.ListContactsOutput{
			Contacts: []ssmcontactstypes.Contact{
				{ContactArn: ptr.String("arn:contact/alice"), Alias: ptr.String("alice"),
					Type: ssmcontactstypes.ContactTypePersonal},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListContacts", mock.Anything,
		mock.MatchedBy(func(in *ssmcontacts.ListContactsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&ssmcontacts.ListContactsOutput{
			Contacts: []ssmcontactstypes.Contact{
				{ContactArn: ptr.String("arn:contact/escalation"), Alias: ptr.String("escalation"),
					Type: ssmcontactstypes.ContactTypeEscalation},
			},
		}, nil).Once()

	lister := SSMContactsContactLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("alice", resources[0].(*SSMContactsContact).String())
	a.Equal("ESCALATION", resources[1].(*SSMContactsContact).Type)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMContactsContact_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMContactsClient)

	mockSvc.On("DeleteContact", mock.Anything, &ssmcontacts.DeleteContactInput{
		ContactId: ptr.String("arn:contact/alice"),
	}).Return(&ssmcontacts.DeleteContactOutput{}, nil)

	r := SSMContactsContact{svc: mockSvc, ARN: ptr.String("arn:contact/alice"), Alias: ptr.String("alice")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMContactsContact_Properties(t *testing.T) {
	a := assert.New(t)

	r := SSMContactsContact{
		ARN:         ptr.String("arn:contact/alice"),
		Alias:       ptr.String("alice"),
		DisplayName: ptr.String("Alice"),
		Type:        "PERSONAL",
	}

	props := r.Properties()
	a.Equal("arn:contact/alice", props.Get("ARN"))
	a.Equal("alice", props.Get("Alias"))
	a.Equal("Alice", props.Get("DisplayName"))
	a.Equal("PERSONAL", props.Get("Type"))
	a.Equal("alice", r.String())
}
