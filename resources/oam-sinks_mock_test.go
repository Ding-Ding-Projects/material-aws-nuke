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

type mockOAMSinkClient struct {
	mock.Mock
}

func (m *mockOAMSinkClient) ListSinks(ctx context.Context,
	params *oam.ListSinksInput, _ ...func(*oam.Options),
) (*oam.ListSinksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*oam.ListSinksOutput), args.Error(1)
}

func (m *mockOAMSinkClient) ListTagsForResource(ctx context.Context,
	params *oam.ListTagsForResourceInput, _ ...func(*oam.Options),
) (*oam.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*oam.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockOAMSinkClient) DeleteSink(ctx context.Context,
	params *oam.DeleteSinkInput, _ ...func(*oam.Options),
) (*oam.DeleteSinkOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*oam.DeleteSinkOutput), args.Error(1)
}

func Test_Mock_OAMSink_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOAMSinkClient)

	mockSvc.On("ListSinks", mock.Anything, mock.MatchedBy(func(in *oam.ListSinksInput) bool {
		return in.NextToken == nil
	})).Return(&oam.ListSinksOutput{
		Items: []oamtypes.ListSinksItem{
			{
				Id:   ptr.String("id-1"),
				Name: ptr.String("name-1"),
				Arn:  ptr.String("arn-1"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSinks", mock.Anything, mock.MatchedBy(func(in *oam.ListSinksInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&oam.ListSinksOutput{
		Items: []oamtypes.ListSinksItem{
			{
				Id:   ptr.String("id-2"),
				Name: ptr.String("name-2"),
				Arn:  ptr.String("arn-2"),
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

	lister := OAMSinkLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*OAMSink)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*OAMSink)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_OAMSink_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOAMSinkClient)

	resource := OAMSink{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteSink", mock.Anything, &oam.DeleteSinkInput{
		Identifier: resource.ARN,
	}).Return(&oam.DeleteSinkOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_OAMSink_Properties(t *testing.T) {
	a := assert.New(t)

	resource := OAMSink{
		ID:   ptr.String("id-1"),
		Name: ptr.String("name-1"),
		ARN:  ptr.String("arn-1"),
		Tags: map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_OAMSink_String(t *testing.T) {
	a := assert.New(t)

	resource := OAMSink{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}
