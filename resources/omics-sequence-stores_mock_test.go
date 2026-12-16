package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/omics"
	omicstypes "github.com/aws/aws-sdk-go-v2/service/omics/types"
)

// mockOmicsClient implements the client interfaces of the HealthOmics resources.
type mockOmicsClient struct {
	mock.Mock
}

func (m *mockOmicsClient) ListSequenceStores(ctx context.Context, params *omics.ListSequenceStoresInput,
	_ ...func(*omics.Options)) (*omics.ListSequenceStoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListSequenceStoresOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteSequenceStore(ctx context.Context, params *omics.DeleteSequenceStoreInput,
	_ ...func(*omics.Options)) (*omics.DeleteSequenceStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteSequenceStoreOutput), args.Error(1)
}

func (m *mockOmicsClient) ListReadSets(ctx context.Context, params *omics.ListReadSetsInput,
	_ ...func(*omics.Options)) (*omics.ListReadSetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListReadSetsOutput), args.Error(1)
}

func (m *mockOmicsClient) BatchDeleteReadSet(ctx context.Context, params *omics.BatchDeleteReadSetInput,
	_ ...func(*omics.Options)) (*omics.BatchDeleteReadSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.BatchDeleteReadSetOutput), args.Error(1)
}

func (m *mockOmicsClient) ListReferenceStores(ctx context.Context, params *omics.ListReferenceStoresInput,
	_ ...func(*omics.Options)) (*omics.ListReferenceStoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListReferenceStoresOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteReferenceStore(ctx context.Context, params *omics.DeleteReferenceStoreInput,
	_ ...func(*omics.Options)) (*omics.DeleteReferenceStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteReferenceStoreOutput), args.Error(1)
}

func (m *mockOmicsClient) ListReferences(ctx context.Context, params *omics.ListReferencesInput,
	_ ...func(*omics.Options)) (*omics.ListReferencesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListReferencesOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteReference(ctx context.Context, params *omics.DeleteReferenceInput,
	_ ...func(*omics.Options)) (*omics.DeleteReferenceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteReferenceOutput), args.Error(1)
}

func (m *mockOmicsClient) ListVariantStores(ctx context.Context, params *omics.ListVariantStoresInput,
	_ ...func(*omics.Options)) (*omics.ListVariantStoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListVariantStoresOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteVariantStore(ctx context.Context, params *omics.DeleteVariantStoreInput,
	_ ...func(*omics.Options)) (*omics.DeleteVariantStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteVariantStoreOutput), args.Error(1)
}

func (m *mockOmicsClient) ListAnnotationStores(ctx context.Context, params *omics.ListAnnotationStoresInput,
	_ ...func(*omics.Options)) (*omics.ListAnnotationStoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListAnnotationStoresOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteAnnotationStore(ctx context.Context, params *omics.DeleteAnnotationStoreInput,
	_ ...func(*omics.Options)) (*omics.DeleteAnnotationStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteAnnotationStoreOutput), args.Error(1)
}

func (m *mockOmicsClient) ListWorkflows(ctx context.Context, params *omics.ListWorkflowsInput,
	_ ...func(*omics.Options)) (*omics.ListWorkflowsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListWorkflowsOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteWorkflow(ctx context.Context, params *omics.DeleteWorkflowInput,
	_ ...func(*omics.Options)) (*omics.DeleteWorkflowOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteWorkflowOutput), args.Error(1)
}

func (m *mockOmicsClient) ListRunGroups(ctx context.Context, params *omics.ListRunGroupsInput,
	_ ...func(*omics.Options)) (*omics.ListRunGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListRunGroupsOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteRunGroup(ctx context.Context, params *omics.DeleteRunGroupInput,
	_ ...func(*omics.Options)) (*omics.DeleteRunGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteRunGroupOutput), args.Error(1)
}

func (m *mockOmicsClient) ListRunCaches(ctx context.Context, params *omics.ListRunCachesInput,
	_ ...func(*omics.Options)) (*omics.ListRunCachesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.ListRunCachesOutput), args.Error(1)
}

func (m *mockOmicsClient) DeleteRunCache(ctx context.Context, params *omics.DeleteRunCacheInput,
	_ ...func(*omics.Options)) (*omics.DeleteRunCacheOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*omics.DeleteRunCacheOutput), args.Error(1)
}

func expectOmicsSequenceStores(mockSvc *mockOmicsClient) {
	mockSvc.On("ListSequenceStores", mock.Anything, mock.MatchedBy(func(in *omics.ListSequenceStoresInput) bool {
		return in.NextToken == nil
	})).Return(&omics.ListSequenceStoresOutput{
		SequenceStores: []omicstypes.SequenceStoreDetail{{
			Id:     ptr.String("seq-1"),
			Name:   ptr.String("samples"),
			Status: omicstypes.SequenceStoreStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListSequenceStores", mock.Anything, mock.MatchedBy(func(in *omics.ListSequenceStoresInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&omics.ListSequenceStoresOutput{
		SequenceStores: []omicstypes.SequenceStoreDetail{{
			Id:     ptr.String("seq-2"),
			Status: omicstypes.SequenceStoreStatusDeleting,
		}},
	}, nil).Once()
}

func Test_Mock_OmicsSequenceStore_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)
	expectOmicsSequenceStores(mockSvc)

	lister := OmicsSequenceStoreLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("samples", resources[0].(*OmicsSequenceStore).String())
	a.Nil(resources[0].(*OmicsSequenceStore).Filter())
	a.Equal("seq-2", resources[1].(*OmicsSequenceStore).String())
	a.NotNil(resources[1].(*OmicsSequenceStore).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsSequenceStore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteSequenceStore", mock.Anything, &omics.DeleteSequenceStoreInput{
		Id: ptr.String("seq-1"),
	}).Return(&omics.DeleteSequenceStoreOutput{}, nil).Once()

	r := OmicsSequenceStore{svc: mockSvc, ID: ptr.String("seq-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsSequenceStore_Properties(t *testing.T) {
	a := assert.New(t)

	r := OmicsSequenceStore{ID: ptr.String("seq-1"), Name: ptr.String("samples"), Status: "ACTIVE"}

	props := r.Properties()
	a.Equal("seq-1", props.Get("ID"))
	a.Equal("samples", props.Get("Name"))
	a.Equal("ACTIVE", props.Get("Status"))
}
