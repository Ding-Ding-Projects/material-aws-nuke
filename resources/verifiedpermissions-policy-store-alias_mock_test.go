package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/verifiedpermissions"
	vptypes "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions/types"
)

func Test_Mock_VerifiedPermissionsPolicyStoreAlias_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVerifiedPermissionsClient)

	mockSvc.On("ListPolicyStoreAliases", mock.Anything,
		mock.MatchedBy(func(in *verifiedpermissions.ListPolicyStoreAliasesInput) bool { return in.NextToken == nil })).
		Return(&verifiedpermissions.ListPolicyStoreAliasesOutput{
			PolicyStoreAliases: []vptypes.PolicyStoreAliasItem{
				{AliasName: ptr.String("policy-store-alias/one"), PolicyStoreId: ptr.String("store-1"),
					State: vptypes.AliasStateActive},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListPolicyStoreAliases", mock.Anything,
		mock.MatchedBy(func(in *verifiedpermissions.ListPolicyStoreAliasesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&verifiedpermissions.ListPolicyStoreAliasesOutput{
			PolicyStoreAliases: []vptypes.PolicyStoreAliasItem{
				{AliasName: ptr.String("policy-store-alias/two"), State: vptypes.AliasStatePendingDeletion},
			},
		}, nil).Once()

	lister := VerifiedPermissionsPolicyStoreAliasLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("policy-store-alias/one", resources[0].(*VerifiedPermissionsPolicyStoreAlias).String())
	a.Equal("PendingDeletion", resources[1].(*VerifiedPermissionsPolicyStoreAlias).State)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VerifiedPermissionsPolicyStoreAlias_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVerifiedPermissionsClient)

	mockSvc.On("DeletePolicyStoreAlias", mock.Anything, &verifiedpermissions.DeletePolicyStoreAliasInput{
		AliasName:    ptr.String("policy-store-alias/one"),
		DeletionMode: vptypes.DeletionModeHardDelete,
	}).Return(&verifiedpermissions.DeletePolicyStoreAliasOutput{}, nil)

	r := VerifiedPermissionsPolicyStoreAlias{svc: mockSvc, Name: ptr.String("policy-store-alias/one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VerifiedPermissionsPolicyStoreAlias_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := VerifiedPermissionsPolicyStoreAlias{
		Name:          ptr.String("policy-store-alias/one"),
		ARN:           ptr.String("arn:alias/one"),
		PolicyStoreID: ptr.String("store-1"),
		State:         "Active",
		CreatedAt:     &now,
	}

	props := r.Properties()
	a.Equal("policy-store-alias/one", props.Get("Name"))
	a.Equal("arn:alias/one", props.Get("ARN"))
	a.Equal("store-1", props.Get("PolicyStoreID"))
	a.Equal("Active", props.Get("State"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("policy-store-alias/one", r.String())
}
