package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/securitylake"
	securitylaketypes "github.com/aws/aws-sdk-go-v2/service/securitylake/types"
)

func Test_Mock_SecurityLakeCustomLogSource_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("ListLogSources", mock.Anything,
		mock.MatchedBy(func(in *securitylake.ListLogSourcesInput) bool {
			return in.NextToken == nil && in.Regions[0] == "us-east-2" && in.Accounts[0] == "012345678901"
		})).
		Return(&securitylake.ListLogSourcesOutput{
			Sources: []securitylaketypes.LogSource{
				{
					Account: ptr.String("012345678901"),
					Region:  ptr.String("us-east-2"),
					Sources: []securitylaketypes.LogSourceResource{
						&securitylaketypes.LogSourceResourceMemberAwsLogSource{
							Value: securitylaketypes.AwsLogSourceResource{SourceName: securitylaketypes.AwsLogSourceNameCloudTrailMgmt},
						},
						&securitylaketypes.LogSourceResourceMemberCustomLogSource{
							Value: securitylaketypes.CustomLogSourceResource{
								SourceName:    ptr.String("firewall"),
								SourceVersion: ptr.String("1.0"),
								Provider: &securitylaketypes.CustomLogSourceProvider{
									RoleArn:  ptr.String("arn:aws:iam::012345678901:role/provider"),
									Location: ptr.String("s3://bucket/ext/firewall/"),
								},
							},
						},
					},
				},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListLogSources", mock.Anything,
		mock.MatchedBy(func(in *securitylake.ListLogSourcesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&securitylake.ListLogSourcesOutput{
			Sources: []securitylaketypes.LogSource{
				{Sources: []securitylaketypes.LogSourceResource{
					&securitylaketypes.LogSourceResourceMemberCustomLogSource{
						Value: securitylaketypes.CustomLogSourceResource{SourceName: ptr.String("proxy")},
					},
				}},
			},
		}, nil).Once()

	lister := SecurityLakeCustomLogSourceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*SecurityLakeCustomLogSource)
	a.Equal("firewall", first.String())
	a.Equal("1.0", *first.Version)
	a.Equal("arn:aws:iam::012345678901:role/provider", *first.ProviderRoleARN)
	a.Equal("proxy", resources[1].(*SecurityLakeCustomLogSource).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SecurityLakeCustomLogSource_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSecurityLakeClient)

	mockSvc.On("DeleteCustomLogSource", mock.Anything, &securitylake.DeleteCustomLogSourceInput{
		SourceName:    ptr.String("firewall"),
		SourceVersion: ptr.String("1.0"),
	}).Return(&securitylake.DeleteCustomLogSourceOutput{}, nil)

	r := SecurityLakeCustomLogSource{svc: mockSvc, Name: ptr.String("firewall"), Version: ptr.String("1.0")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SecurityLakeCustomLogSource_Properties(t *testing.T) {
	a := assert.New(t)

	r := SecurityLakeCustomLogSource{
		Name:             ptr.String("firewall"),
		Version:          ptr.String("1.0"),
		ProviderRoleARN:  ptr.String("arn:aws:iam::012345678901:role/provider"),
		ProviderLocation: ptr.String("s3://bucket/ext/firewall/"),
	}

	props := r.Properties()
	a.Equal("firewall", props.Get("Name"))
	a.Equal("1.0", props.Get("Version"))
	a.Equal("arn:aws:iam::012345678901:role/provider", props.Get("ProviderRoleARN"))
	a.Equal("s3://bucket/ext/firewall/", props.Get("ProviderLocation"))
	a.Equal("firewall", r.String())
}
