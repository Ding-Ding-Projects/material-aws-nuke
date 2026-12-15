package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/schemas"
	schemastypes "github.com/aws/aws-sdk-go-v2/service/schemas/types"
)

func Test_Mock_SchemasDiscoverer_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSchemasClient)

	mockSvc.On("ListDiscoverers", mock.Anything, mock.MatchedBy(func(in *schemas.ListDiscoverersInput) bool {
		return in.NextToken == nil
	})).Return(&schemas.ListDiscoverersOutput{
		Discoverers: []schemastypes.DiscovererSummary{{
			DiscovererId: ptr.String("events-event-bus-default"),
			State:        schemastypes.DiscovererStateStarted,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListDiscoverers", mock.Anything, mock.MatchedBy(func(in *schemas.ListDiscoverersInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&schemas.ListDiscoverersOutput{
		Discoverers: []schemastypes.DiscovererSummary{{
			DiscovererId: ptr.String("events-event-bus-custom"),
			State:        schemastypes.DiscovererStateStopped,
		}},
	}, nil).Once()

	lister := SchemasDiscovererLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("STARTED", resources[0].(*SchemasDiscoverer).State)
	a.Equal("events-event-bus-custom", resources[1].(*SchemasDiscoverer).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SchemasDiscoverer_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSchemasClient)

	mockSvc.On("DeleteDiscoverer", mock.Anything, &schemas.DeleteDiscovererInput{
		DiscovererId: ptr.String("events-event-bus-default"),
	}).Return(&schemas.DeleteDiscovererOutput{}, nil).Once()

	r := SchemasDiscoverer{svc: mockSvc, ID: ptr.String("events-event-bus-default")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_SchemasDiscoverer_Properties(t *testing.T) {
	a := assert.New(t)

	r := SchemasDiscoverer{
		ID:           ptr.String("events-event-bus-default"),
		SourceARN:    ptr.String("arn:aws:events:us-east-2:012345678901:event-bus/default"),
		State:        "STARTED",
		CrossAccount: ptr.Bool(true),
		Tags:         map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("events-event-bus-default", props.Get("ID"))
	a.Equal("arn:aws:events:us-east-2:012345678901:event-bus/default", props.Get("SourceARN"))
	a.Equal("STARTED", props.Get("State"))
	a.Equal("true", props.Get("CrossAccount"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("events-event-bus-default", r.String())
}
