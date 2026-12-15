package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"
	workspaceswebtypes "github.com/aws/aws-sdk-go-v2/service/workspacesweb/types"
)

func Test_Mock_WorkSpacesWebTrustStore_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListTrustStores", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListTrustStoresInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListTrustStoresOutput{
			TrustStores: []workspaceswebtypes.TrustStoreSummary{{TrustStoreArn: ptr.String("arn:one")}},
			NextToken:   ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListTrustStores", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListTrustStoresInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListTrustStoresOutput{
			TrustStores: []workspaceswebtypes.TrustStoreSummary{{TrustStoreArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebTrustStoreLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebTrustStore).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebTrustStore).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebTrustStore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteTrustStore", mock.Anything, &workspacesweb.DeleteTrustStoreInput{
		TrustStoreArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteTrustStoreOutput{}, nil)

	r := WorkSpacesWebTrustStore{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebTrustStore_Properties(t *testing.T) {
	a := assert.New(t)

	r := WorkSpacesWebTrustStore{ARN: ptr.String("arn:one")}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("arn:one", r.String())
}
