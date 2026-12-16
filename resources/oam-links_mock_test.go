package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/oam"
	oamtypes "github.com/aws/aws-sdk-go-v2/service/oam/types"
)

type mockOAMLinkClient struct {
	mock.Mock
}

func (m *mockOAMLinkClient) ListLinks(ctx context.Context,
	params *oam.ListLinksInput, _ ...func(*oam.Options),
) (*oam.ListLinksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*oam.ListLinksOutput), args.Error(1)
}

func (m *mockOAMLinkClient) ListTagsForResource(ctx context.Context,
	params *oam.ListTagsForResourceInput, _ ...func(*oam.Options),
) (*oam.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*oam.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockOAMLinkClient) DeleteLink(ctx context.Context,
	params *oam.DeleteLinkInput, _ ...func(*oam.Options),
) (*oam.DeleteLinkOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*oam.DeleteLinkOutput), args.Error(1)
}

func Test_Mock_OAMLink_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOAMLinkClient)

	mockSvc.On("ListLinks", mock.Anything, mock.MatchedBy(func(in *oam.ListLinksInput) bool {
		return in.NextToken == nil
	})).Return(&oam.ListLinksOutput{
		Items: []oamtypes.ListLinksItem{
			{
				Id:      ptr.String("id-1"),
				Label:   ptr.String("label-1"),
				Arn:     ptr.String("arn-1"),
				SinkArn: ptr.String("sinkarn-1"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListLinks", mock.Anything, mock.MatchedBy(func(in *oam.ListLinksInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&oam.ListLinksOutput{
		Items: []oamtypes.ListLinksItem{
			{
				Id:      ptr.String("id-2"),
				Label:   ptr.String("label-2"),
				Arn:     ptr.String("arn-2"),
				SinkArn: ptr.String("sinkarn-2"),
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &oam.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&oam.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &oam.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&oam.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	lister := OAMLinkLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*OAMLink)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("label-1", ptr.ToString(first.Label))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("sinkarn-1", ptr.ToString(first.SinkARN))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*OAMLink)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_OAMLink_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOAMLinkClient)

	resource := OAMLink{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteLink", mock.Anything, &oam.DeleteLinkInput{
		Identifier: resource.ARN,
	}).Return(&oam.DeleteLinkOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_OAMLink_Properties(t *testing.T) {
	a := assert.New(t)

	resource := OAMLink{
		ID:      ptr.String("id-1"),
		Label:   ptr.String("label-1"),
		ARN:     ptr.String("arn-1"),
		SinkARN: ptr.String("sinkarn-1"),
		Tags:    map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("label-1", props.Get("Label"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("sinkarn-1", props.Get("SinkARN"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_OAMLink_String(t *testing.T) {
	a := assert.New(t)

	resource := OAMLink{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}
