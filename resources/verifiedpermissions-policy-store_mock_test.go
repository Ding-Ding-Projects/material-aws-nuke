package resources

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/verifiedpermissions"
	vptypes "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions/types"

	libsettings "github.com/ekristen/libnuke/pkg/settings"
)

type mockVerifiedPermissionsClient struct {
	mock.Mock
}

func (m *mockVerifiedPermissionsClient) ListPolicyStores(ctx context.Context, params *verifiedpermissions.ListPolicyStoresInput,
	_ ...func(*verifiedpermissions.Options)) (*verifiedpermissions.ListPolicyStoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*verifiedpermissions.ListPolicyStoresOutput), args.Error(1)
}

func (m *mockVerifiedPermissionsClient) GetPolicyStore(ctx context.Context, params *verifiedpermissions.GetPolicyStoreInput,
	_ ...func(*verifiedpermissions.Options)) (*verifiedpermissions.GetPolicyStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*verifiedpermissions.GetPolicyStoreOutput), args.Error(1)
}

func (m *mockVerifiedPermissionsClient) UpdatePolicyStore(ctx context.Context, params *verifiedpermissions.UpdatePolicyStoreInput,
	_ ...func(*verifiedpermissions.Options)) (*verifiedpermissions.UpdatePolicyStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*verifiedpermissions.UpdatePolicyStoreOutput), args.Error(1)
}

func (m *mockVerifiedPermissionsClient) DeletePolicyStore(ctx context.Context, params *verifiedpermissions.DeletePolicyStoreInput,
	_ ...func(*verifiedpermissions.Options)) (*verifiedpermissions.DeletePolicyStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*verifiedpermissions.DeletePolicyStoreOutput), args.Error(1)
}

func (m *mockVerifiedPermissionsClient) ListPolicyStoreAliases(ctx context.Context, params *verifiedpermissions.ListPolicyStoreAliasesInput,
	_ ...func(*verifiedpermissions.Options)) (*verifiedpermissions.ListPolicyStoreAliasesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*verifiedpermissions.ListPolicyStoreAliasesOutput), args.Error(1)
}

func (m *mockVerifiedPermissionsClient) DeletePolicyStoreAlias(ctx context.Context, params *verifiedpermissions.DeletePolicyStoreAliasInput,
	_ ...func(*verifiedpermissions.Options)) (*verifiedpermissions.DeletePolicyStoreAliasOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*verifiedpermissions.DeletePolicyStoreAliasOutput), args.Error(1)
}

func Test_Mock_VerifiedPermissionsPolicyStore_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVerifiedPermissionsClient)

	mockSvc.On("ListPolicyStores", mock.Anything,
		mock.MatchedBy(func(in *verifiedpermissions.ListPolicyStoresInput) bool { return in.NextToken == nil })).
		Return(&verifiedpermissions.ListPolicyStoresOutput{
			PolicyStores: []vptypes.PolicyStoreItem{
				{PolicyStoreId: ptr.String("store-1"), Arn: ptr.String("arn:store-1")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListPolicyStores", mock.Anything,
		mock.MatchedBy(func(in *verifiedpermissions.ListPolicyStoresInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&verifiedpermissions.ListPolicyStoresOutput{
			PolicyStores: []vptypes.PolicyStoreItem{
				{PolicyStoreId: ptr.String("store-2"), Arn: ptr.String("arn:store-2")},
			},
		}, nil).Once()
	mockSvc.On("GetPolicyStore", mock.Anything, &verifiedpermissions.GetPolicyStoreInput{
		PolicyStoreId: ptr.String("store-1"),
		Tags:          true,
	}).Return(&verifiedpermissions.GetPolicyStoreOutput{
		PolicyStoreId:      ptr.String("store-1"),
		DeletionProtection: vptypes.DeletionProtectionEnabled,
		ValidationSettings: &vptypes.ValidationSettings{Mode: vptypes.ValidationModeStrict},
		Tags:               map[string]string{"Env": "test"},
	}, nil)
	// A store that cannot be described is still listed with what the summary holds.
	mockSvc.On("GetPolicyStore", mock.Anything, &verifiedpermissions.GetPolicyStoreInput{
		PolicyStoreId: ptr.String("store-2"),
		Tags:          true,
	}).Return((*verifiedpermissions.GetPolicyStoreOutput)(nil), errors.New("access denied"))

	lister := VerifiedPermissionsPolicyStoreLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*VerifiedPermissionsPolicyStore)
	a.Equal("store-1", first.String())
	a.Equal("ENABLED", first.DeletionProtection)
	a.Equal("test", first.Tags["Env"])
	a.Equal(vptypes.ValidationModeStrict, first.validationSettings.Mode)
	second := resources[1].(*VerifiedPermissionsPolicyStore)
	a.Equal("store-2", second.String())
	a.Equal("", second.DeletionProtection)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VerifiedPermissionsPolicyStore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVerifiedPermissionsClient)

	mockSvc.On("DeletePolicyStore", mock.Anything, &verifiedpermissions.DeletePolicyStoreInput{
		PolicyStoreId: ptr.String("store-1"),
	}).Return(&verifiedpermissions.DeletePolicyStoreOutput{}, nil)

	r := VerifiedPermissionsPolicyStore{svc: mockSvc, ID: ptr.String("store-1"), DeletionProtection: "ENABLED"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "UpdatePolicyStore", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VerifiedPermissionsPolicyStore_Remove_DisableDeletionProtection(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVerifiedPermissionsClient)

	mockSvc.On("UpdatePolicyStore", mock.Anything, &verifiedpermissions.UpdatePolicyStoreInput{
		PolicyStoreId:      ptr.String("store-1"),
		ValidationSettings: &vptypes.ValidationSettings{Mode: vptypes.ValidationModeStrict},
		DeletionProtection: vptypes.DeletionProtectionDisabled,
		Description:        ptr.String("orders"),
	}).Return(&verifiedpermissions.UpdatePolicyStoreOutput{}, nil).Once()
	mockSvc.On("DeletePolicyStore", mock.Anything, &verifiedpermissions.DeletePolicyStoreInput{
		PolicyStoreId: ptr.String("store-1"),
	}).Return(&verifiedpermissions.DeletePolicyStoreOutput{}, nil).Once()

	r := VerifiedPermissionsPolicyStore{
		svc:                mockSvc,
		ID:                 ptr.String("store-1"),
		Description:        ptr.String("orders"),
		DeletionProtection: "ENABLED",
		validationSettings: &vptypes.ValidationSettings{Mode: vptypes.ValidationModeStrict},
	}
	r.Settings(&libsettings.Setting{"DisableDeletionProtection": true})
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VerifiedPermissionsPolicyStore_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := VerifiedPermissionsPolicyStore{
		ID:                 ptr.String("store-1"),
		ARN:                ptr.String("arn:store-1"),
		Description:        ptr.String("orders"),
		DeletionProtection: "ENABLED",
		CreatedDate:        &now,
		Tags:               map[string]string{"Env": "test"},
	}

	props := r.Properties()
	a.Equal("store-1", props.Get("ID"))
	a.Equal("arn:store-1", props.Get("ARN"))
	a.Equal("orders", props.Get("Description"))
	a.Equal("ENABLED", props.Get("DeletionProtection"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedDate"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("store-1", r.String())
}
