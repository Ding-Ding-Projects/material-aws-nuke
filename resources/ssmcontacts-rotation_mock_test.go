package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ssmcontacts"
	ssmcontactstypes "github.com/aws/aws-sdk-go-v2/service/ssmcontacts/types"
)

func Test_Mock_SSMContactsRotation_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMContactsClient)

	mockSvc.On("ListRotations", mock.Anything,
		mock.MatchedBy(func(in *ssmcontacts.ListRotationsInput) bool { return in.NextToken == nil })).
		Return(&ssmcontacts.ListRotationsOutput{
			Rotations: []ssmcontactstypes.Rotation{
				{RotationArn: ptr.String("arn:rotation/one"), Name: ptr.String("one")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListRotations", mock.Anything,
		mock.MatchedBy(func(in *ssmcontacts.ListRotationsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&ssmcontacts.ListRotationsOutput{
			Rotations: []ssmcontactstypes.Rotation{
				{RotationArn: ptr.String("arn:rotation/two"), Name: ptr.String("two")},
			},
		}, nil).Once()

	lister := SSMContactsRotationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*SSMContactsRotation).String())
	a.Equal("two", resources[1].(*SSMContactsRotation).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMContactsRotation_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMContactsClient)

	mockSvc.On("DeleteRotation", mock.Anything, &ssmcontacts.DeleteRotationInput{
		RotationId: ptr.String("arn:rotation/one"),
	}).Return(&ssmcontacts.DeleteRotationOutput{}, nil)

	r := SSMContactsRotation{svc: mockSvc, ARN: ptr.String("arn:rotation/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMContactsRotation_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := SSMContactsRotation{
		ARN:        ptr.String("arn:rotation/one"),
		Name:       ptr.String("one"),
		TimeZoneID: ptr.String("America/Toronto"),
		StartTime:  &now,
	}

	props := r.Properties()
	a.Equal("arn:rotation/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("America/Toronto", props.Get("TimeZoneID"))
	a.Equal(now.Format(time.RFC3339), props.Get("StartTime"))
	a.Equal("one", r.String())
}
