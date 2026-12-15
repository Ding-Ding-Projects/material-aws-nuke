package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/glacier"
	glaciertypes "github.com/aws/aws-sdk-go-v2/service/glacier/types"
)

type mockGlacierVaultClient struct {
	mock.Mock
}

func (m *mockGlacierVaultClient) ListVaults(ctx context.Context, params *glacier.ListVaultsInput,
	_ ...func(*glacier.Options)) (*glacier.ListVaultsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*glacier.ListVaultsOutput), args.Error(1)
}

func (m *mockGlacierVaultClient) DeleteVault(ctx context.Context, params *glacier.DeleteVaultInput,
	_ ...func(*glacier.Options)) (*glacier.DeleteVaultOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*glacier.DeleteVaultOutput), args.Error(1)
}

func Test_Mock_GlacierVault_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockGlacierVaultClient)

	mockSvc.On("ListVaults", mock.Anything, mock.MatchedBy(func(in *glacier.ListVaultsInput) bool {
		return *in.AccountId == "-" && in.Marker == nil
	})).Return(&glacier.ListVaultsOutput{
		VaultList: []glaciertypes.DescribeVaultOutput{{
			VaultName:        ptr.String("vault-1"),
			NumberOfArchives: 3,
		}},
		Marker: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListVaults", mock.Anything, mock.MatchedBy(func(in *glacier.ListVaultsInput) bool {
		return *in.AccountId == "-" && in.Marker != nil && *in.Marker == mockNextPageToken
	})).Return(&glacier.ListVaultsOutput{
		VaultList: []glaciertypes.DescribeVaultOutput{{
			VaultName: ptr.String("vault-2"),
		}},
	}, nil).Once()

	lister := GlacierVaultLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal(int64(3), resources[0].(*GlacierVault).NumberOfArchives)
	a.Equal("vault-2", *resources[1].(*GlacierVault).Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GlacierVault_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockGlacierVaultClient)

	mockSvc.On("DeleteVault", mock.Anything, &glacier.DeleteVaultInput{
		AccountId: ptr.String("-"),
		VaultName: ptr.String("vault-1"),
	}).Return(&glacier.DeleteVaultOutput{}, nil).Once()

	r := GlacierVault{svc: mockSvc, Name: ptr.String("vault-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_GlacierVault_Properties(t *testing.T) {
	a := assert.New(t)

	r := GlacierVault{
		Name:             ptr.String("vault-1"),
		ARN:              ptr.String("arn:aws:glacier:us-east-2:012345678901:vaults/vault-1"),
		CreationDate:     ptr.String("2026-01-02T03:04:05.000Z"),
		NumberOfArchives: 2,
		SizeInBytes:      2048,
	}

	props := r.Properties()
	a.Equal("vault-1", props.Get("Name"))
	a.Equal("2026-01-02T03:04:05.000Z", props.Get("CreationDate"))
	a.Equal("2", props.Get("NumberOfArchives"))
	a.Equal("2048", props.Get("SizeInBytes"))
	a.Equal("vault-1", r.String())
}
