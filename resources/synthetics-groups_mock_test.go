package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/synthetics"
	synthetictypes "github.com/aws/aws-sdk-go-v2/service/synthetics/types"
)

func Test_Mock_SyntheticsGroup_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSyntheticsClient)

	mockSvc.On("ListGroups", mock.Anything, mock.MatchedBy(func(in *synthetics.ListGroupsInput) bool {
		return in.NextToken == nil
	})).Return(&synthetics.ListGroupsOutput{
		Groups: []synthetictypes.GroupSummary{{
			Id:   ptr.String("group-1"),
			Name: ptr.String("group-one"),
			Arn:  ptr.String("arn:aws:synthetics:us-east-2:012345678901:group:group-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListGroups", mock.Anything, mock.MatchedBy(func(in *synthetics.ListGroupsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&synthetics.ListGroupsOutput{
		Groups: []synthetictypes.GroupSummary{{
			Id:   ptr.String("group-2"),
			Name: ptr.String("group-two"),
			Arn:  ptr.String("arn:aws:synthetics:eu-west-1:012345678901:group:group-2"),
		}},
	}, nil).Once()

	lister := SyntheticsGroupLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*SyntheticsGroup)
	a.Equal("us-east-2", first.HomeRegion)
	a.Nil(first.Filter())

	second := resources[1].(*SyntheticsGroup)
	a.Equal("eu-west-1", second.HomeRegion)
	a.NotNil(second.Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SyntheticsGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSyntheticsClient)

	mockSvc.On("DeleteGroup", mock.Anything, &synthetics.DeleteGroupInput{
		GroupIdentifier: ptr.String("group-1"),
	}).Return(&synthetics.DeleteGroupOutput{}, nil).Once()

	r := SyntheticsGroup{svc: mockSvc, ID: ptr.String("group-1"), Name: ptr.String("group-one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_SyntheticsGroup_Properties(t *testing.T) {
	a := assert.New(t)

	r := SyntheticsGroup{
		ID:         ptr.String("group-1"),
		Name:       ptr.String("group-one"),
		ARN:        ptr.String("arn:aws:synthetics:us-east-2:012345678901:group:group-1"),
		HomeRegion: "us-east-2",
	}

	props := r.Properties()
	a.Equal("group-1", props.Get("ID"))
	a.Equal("group-one", props.Get("Name"))
	a.Equal("us-east-2", props.Get("HomeRegion"))
	a.Equal("group-one", r.String())
}
