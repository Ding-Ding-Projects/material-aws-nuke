package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/b2bi"
	b2bitypes "github.com/aws/aws-sdk-go-v2/service/b2bi/types"
)

type mockB2BiTransformerClient struct {
	mock.Mock
}

func (m *mockB2BiTransformerClient) ListTransformers(ctx context.Context, params *b2bi.ListTransformersInput,
	_ ...func(*b2bi.Options)) (*b2bi.ListTransformersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.ListTransformersOutput), args.Error(1)
}

func (m *mockB2BiTransformerClient) DeleteTransformer(ctx context.Context, params *b2bi.DeleteTransformerInput,
	_ ...func(*b2bi.Options)) (*b2bi.DeleteTransformerOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.DeleteTransformerOutput), args.Error(1)
}

func Test_Mock_B2BiTransformer_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiTransformerClient)

	mockSvc.On("ListTransformers", mock.Anything, mock.MatchedBy(func(in *b2bi.ListTransformersInput) bool {
		return in.NextToken == nil
	})).Return(&b2bi.ListTransformersOutput{
		Transformers: []b2bitypes.TransformerSummary{
			{TransformerId: ptr.String("tr-1"), Name: ptr.String("first"), Status: b2bitypes.TransformerStatusActive},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListTransformers", mock.Anything, mock.MatchedBy(func(in *b2bi.ListTransformersInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&b2bi.ListTransformersOutput{
		Transformers: []b2bitypes.TransformerSummary{
			{TransformerId: ptr.String("tr-2")},
		},
	}, nil).Once()

	lister := B2BiTransformerLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*B2BiTransformer)
	a.Equal("tr-1", *first.ID)
	a.Equal("active", first.Status)
	a.Equal("first", first.String())
	// The second item has no name, so its identifier is used.
	a.Equal("tr-2", resources[1].(*B2BiTransformer).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_B2BiTransformer_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiTransformerClient)

	mockSvc.On("DeleteTransformer", mock.Anything, &b2bi.DeleteTransformerInput{
		TransformerId: ptr.String("tr-1"),
	}).Return(&b2bi.DeleteTransformerOutput{}, nil)

	r := B2BiTransformer{svc: mockSvc, ID: ptr.String("tr-1"), Name: ptr.String("first")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_B2BiTransformer_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := B2BiTransformer{
		ID:        ptr.String("tr-1"),
		Name:      ptr.String("first"),
		Status:    "active",
		CreatedAt: &now,
	}

	props := r.Properties()
	a.Equal("tr-1", props.Get("ID"))
	a.Equal("first", props.Get("Name"))
	a.Equal("active", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("first", r.String())
}
