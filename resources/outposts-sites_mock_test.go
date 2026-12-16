package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/outposts"
	outpoststypes "github.com/aws/aws-sdk-go-v2/service/outposts/types"
)

type mockOutpostsSiteClient struct {
	mock.Mock
}

func (m *mockOutpostsSiteClient) ListSites(ctx context.Context,
	params *outposts.ListSitesInput, _ ...func(*outposts.Options),
) (*outposts.ListSitesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*outposts.ListSitesOutput), args.Error(1)
}

func (m *mockOutpostsSiteClient) DeleteSite(ctx context.Context,
	params *outposts.DeleteSiteInput, _ ...func(*outposts.Options),
) (*outposts.DeleteSiteOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*outposts.DeleteSiteOutput), args.Error(1)
}

func Test_Mock_OutpostsSite_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOutpostsSiteClient)

	mockSvc.On("ListSites", mock.Anything, mock.MatchedBy(func(in *outposts.ListSitesInput) bool {
		return in.NextToken == nil
	})).Return(&outposts.ListSitesOutput{
		Sites: []outpoststypes.Site{
			{
				SiteId:      ptr.String("id-1"),
				Name:        ptr.String("name-1"),
				SiteArn:     ptr.String("arn-1"),
				AccountId:   ptr.String("012345678901"),
				Description: ptr.String("description-1"),
				Tags:        map[string]string{"Environment": "test"},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSites", mock.Anything, mock.MatchedBy(func(in *outposts.ListSitesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&outposts.ListSitesOutput{
		Sites: []outpoststypes.Site{
			{
				SiteId:      ptr.String("id-2"),
				Name:        ptr.String("name-2"),
				SiteArn:     ptr.String("arn-2"),
				AccountId:   ptr.String("012345678901"),
				Description: ptr.String("description-2"),
				Tags:        map[string]string{"Environment": "test"},
			},
		},
	}, nil).Once()

	lister := OutpostsSiteLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*OutpostsSite)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("012345678901", ptr.ToString(first.AccountID))
	a.Equal("description-1", ptr.ToString(first.Description))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*OutpostsSite)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_OutpostsSite_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOutpostsSiteClient)

	resource := OutpostsSite{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteSite", mock.Anything, &outposts.DeleteSiteInput{
		SiteId: resource.ID,
	}).Return(&outposts.DeleteSiteOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_OutpostsSite_Properties(t *testing.T) {
	a := assert.New(t)

	resource := OutpostsSite{
		ID:          ptr.String("id-1"),
		Name:        ptr.String("name-1"),
		ARN:         ptr.String("arn-1"),
		AccountID:   ptr.String("012345678901"),
		Description: ptr.String("description-1"),
		Tags:        map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("012345678901", props.Get("AccountID"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_OutpostsSite_String(t *testing.T) {
	a := assert.New(t)

	resource := OutpostsSite{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_OutpostsSite_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := OutpostsSite{}
	a.Equal([]string{
		OutpostsOutpostResource,
	}, resource.DependsOn())
}
