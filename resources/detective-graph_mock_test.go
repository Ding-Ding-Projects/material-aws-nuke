package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/detective"
	detectivetypes "github.com/aws/aws-sdk-go-v2/service/detective/types"
)

type mockDetectiveGraphClient struct {
	mock.Mock
}

func (m *mockDetectiveGraphClient) ListGraphs(ctx context.Context,
	params *detective.ListGraphsInput, _ ...func(*detective.Options),
) (*detective.ListGraphsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*detective.ListGraphsOutput), args.Error(1)
}

func (m *mockDetectiveGraphClient) ListTagsForResource(ctx context.Context,
	params *detective.ListTagsForResourceInput, _ ...func(*detective.Options),
) (*detective.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*detective.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockDetectiveGraphClient) DeleteGraph(ctx context.Context,
	params *detective.DeleteGraphInput, _ ...func(*detective.Options),
) (*detective.DeleteGraphOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*detective.DeleteGraphOutput), args.Error(1)
}

func Test_DetectiveGraph_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DetectiveGraph{
		ARN:       ptr.String("dg-arn"),
		CreatedAt: &now,
		Tags:      map[string]string{"dg-tag": "dg-tag-value"},
	}

	props := r.Properties()

	a.Equal("dg-arn", props.Get("ARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("dg-tag-value", props.Get("tag:dg-tag"))
}

func Test_DetectiveGraph_String(t *testing.T) {
	a := assert.New(t)

	r := &DetectiveGraph{
		ARN: ptr.String("dg-arn-string"),
	}

	a.Equal("dg-arn-string", r.String())
}

func Test_Mock_DetectiveGraph_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDetectiveGraphClient)

	r := &DetectiveGraph{
		svc: mockSvc,
		ARN: ptr.String("dg-arn-remove"),
	}

	mockSvc.On("DeleteGraph", mock.Anything, &detective.DeleteGraphInput{
		GraphArn: ptr.String("dg-arn-remove"),
	}).Return(&detective.DeleteGraphOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DetectiveGraph_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dg-tag"
	tagValue := "dg-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDetectiveGraphClient)

	firstPage := mock.MatchedBy(func(in *detective.ListGraphsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *detective.ListGraphsInput) bool {
		return aws.ToString(in.NextToken) == "dg-page-2"
	})

	page1 := &detective.ListGraphsOutput{
		GraphList: []detectivetypes.Graph{
			{
				Arn:         ptr.String("dg-arn-0"),
				CreatedTime: &now,
			},
		},
		NextToken: ptr.String("dg-page-2"),
	}
	mockSvc.On("ListGraphs", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &detective.ListGraphsOutput{
		GraphList: []detectivetypes.Graph{
			{
				Arn:         ptr.String("dg-arn-1"),
				CreatedTime: &now,
			},
		},
	}
	mockSvc.On("ListGraphs", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&detective.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := DetectiveGraphLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DetectiveGraph)
	a.Equal("dg-arn-0", aws.ToString(r.ARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DetectiveGraph)
	a.Equal("dg-arn-1", aws.ToString(r.ARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
