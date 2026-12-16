package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/resiliencehub"
	resiliencehubtypes "github.com/aws/aws-sdk-go-v2/service/resiliencehub/types"
)

type mockResilienceHubAppClient struct {
	mock.Mock
}

func (m *mockResilienceHubAppClient) ListApps(ctx context.Context, params *resiliencehub.ListAppsInput,
	_ ...func(*resiliencehub.Options)) (*resiliencehub.ListAppsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*resiliencehub.ListAppsOutput), args.Error(1)
}

func (m *mockResilienceHubAppClient) DeleteApp(ctx context.Context, params *resiliencehub.DeleteAppInput,
	_ ...func(*resiliencehub.Options)) (*resiliencehub.DeleteAppOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*resiliencehub.DeleteAppOutput), args.Error(1)
}

func Test_Mock_ResilienceHubApp_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockResilienceHubAppClient)

	mockSvc.On("ListApps", mock.Anything, mock.MatchedBy(func(in *resiliencehub.ListAppsInput) bool {
		return in.NextToken == nil
	})).Return(&resiliencehub.ListAppsOutput{
		AppSummaries: []resiliencehubtypes.AppSummary{
			{AppArn: ptr.String("arn:aws:resiliencehub:us-east-2:012345678901:app/one"), Name: ptr.String("one"),
				Status: resiliencehubtypes.AppStatusTypeActive},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListApps", mock.Anything, mock.MatchedBy(func(in *resiliencehub.ListAppsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&resiliencehub.ListAppsOutput{
		AppSummaries: []resiliencehubtypes.AppSummary{
			{AppArn: ptr.String("arn:aws:resiliencehub:us-east-2:012345678901:app/two"), Name: ptr.String("two"),
				Status: resiliencehubtypes.AppStatusTypeDeleting},
		},
	}, nil).Once()

	lister := ResilienceHubAppLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*ResilienceHubApp).String())
	a.Equal("two", resources[1].(*ResilienceHubApp).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ResilienceHubApp_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockResilienceHubAppClient)

	arn := "arn:aws:resiliencehub:us-east-2:012345678901:app/one"
	mockSvc.On("DeleteApp", mock.Anything, &resiliencehub.DeleteAppInput{
		AppArn:      ptr.String(arn),
		ForceDelete: ptr.Bool(true),
	}).Return(&resiliencehub.DeleteAppOutput{}, nil)

	r := ResilienceHubApp{svc: mockSvc, ARN: ptr.String(arn), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ResilienceHubApp_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := ResilienceHubApp{
		ARN:                ptr.String("arn:aws:resiliencehub:us-east-2:012345678901:app/one"),
		Name:               ptr.String("one"),
		Status:             "Active",
		ComplianceStatus:   "PolicyMet",
		AssessmentSchedule: "Daily",
		CreationTime:       &now,
	}

	props := r.Properties()
	a.Equal("arn:aws:resiliencehub:us-east-2:012345678901:app/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("Active", props.Get("Status"))
	a.Equal("PolicyMet", props.Get("ComplianceStatus"))
	a.Equal("Daily", props.Get("AssessmentSchedule"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationTime"))
	a.Equal("one", r.String())
}

func Test_Mock_ResilienceHubApp_Filter(t *testing.T) {
	a := assert.New(t)

	a.Nil((&ResilienceHubApp{Name: ptr.String("one"), Status: "Active"}).Filter())
	a.NotNil((&ResilienceHubApp{Name: ptr.String("one"), Status: "Deleting"}).Filter())
}
