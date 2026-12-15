package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/securitylake"
	securitylaketypes "github.com/aws/aws-sdk-go-v2/service/securitylake/types"
)

func Test_Mock_SecurityLakeSubscriber_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("ListSubscribers", mock.Anything,
		mock.MatchedBy(func(in *securitylake.ListSubscribersInput) bool { return in.NextToken == nil })).
		Return(&securitylake.ListSubscribersOutput{
			Subscribers: []securitylaketypes.SubscriberResource{
				{SubscriberId: ptr.String("sub-1"), SubscriberName: ptr.String("one"),
					SubscriberStatus: securitylaketypes.SubscriberStatusActive},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListSubscribers", mock.Anything,
		mock.MatchedBy(func(in *securitylake.ListSubscribersInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&securitylake.ListSubscribersOutput{
			Subscribers: []securitylaketypes.SubscriberResource{
				{SubscriberId: ptr.String("sub-2"), SubscriberName: ptr.String("two")},
			},
		}, nil).Once()

	lister := SecurityLakeSubscriberLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*SecurityLakeSubscriber).String())
	a.Equal("sub-2", *resources[1].(*SecurityLakeSubscriber).ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SecurityLakeSubscriber_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("DeleteSubscriber", mock.Anything, &securitylake.DeleteSubscriberInput{
		SubscriberId: ptr.String("sub-1"),
	}).Return(&securitylake.DeleteSubscriberOutput{}, nil)

	r := SecurityLakeSubscriber{svc: mockSvc, ID: ptr.String("sub-1"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SecurityLakeSubscriber_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := SecurityLakeSubscriber{
		ID:        ptr.String("sub-1"),
		ARN:       ptr.String("arn:subscriber/sub-1"),
		Name:      ptr.String("one"),
		Status:    "ACTIVE",
		CreatedAt: &now,
	}

	props := r.Properties()
	a.Equal("sub-1", props.Get("ID"))
	a.Equal("arn:subscriber/sub-1", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}
