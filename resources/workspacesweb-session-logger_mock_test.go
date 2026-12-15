package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"
	workspaceswebtypes "github.com/aws/aws-sdk-go-v2/service/workspacesweb/types"
)

func Test_Mock_WorkSpacesWebSessionLogger_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListSessionLoggers", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListSessionLoggersInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListSessionLoggersOutput{
			SessionLoggers: []workspaceswebtypes.SessionLoggerSummary{{SessionLoggerArn: ptr.String("arn:one"), DisplayName: ptr.String("one")}},
			NextToken:      ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListSessionLoggers", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListSessionLoggersInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListSessionLoggersOutput{
			SessionLoggers: []workspaceswebtypes.SessionLoggerSummary{{SessionLoggerArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebSessionLoggerLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebSessionLogger).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebSessionLogger).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebSessionLogger_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteSessionLogger", mock.Anything, &workspacesweb.DeleteSessionLoggerInput{
		SessionLoggerArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteSessionLoggerOutput{}, nil)

	r := WorkSpacesWebSessionLogger{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebSessionLogger_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WorkSpacesWebSessionLogger{ARN: ptr.String("arn:one"), DisplayName: ptr.String("one"), CreationDate: &now}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("one", props.Get("DisplayName"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationDate"))
	a.Equal("arn:one", r.String())
}
