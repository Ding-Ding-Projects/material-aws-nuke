package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/datasync"
	datasynctypes "github.com/aws/aws-sdk-go-v2/service/datasync/types"
)

func Test_Mock_DataSyncAgent_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDataSyncClient)

	mockSvc.On("ListAgents", mock.Anything, mock.MatchedBy(func(in *datasync.ListAgentsInput) bool {
		return in.NextToken == nil
	})).Return(&datasync.ListAgentsOutput{
		Agents: []datasynctypes.AgentListEntry{{
			AgentArn: ptr.String("arn:aws:datasync:us-east-2:012345678901:agent/agent-1"),
			Name:     ptr.String("on-prem"),
			Status:   datasynctypes.AgentStatusOnline,
			Platform: &datasynctypes.Platform{Version: ptr.String("2")},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListAgents", mock.Anything, mock.MatchedBy(func(in *datasync.ListAgentsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&datasync.ListAgentsOutput{
		Agents: []datasynctypes.AgentListEntry{{
			AgentArn: ptr.String("arn:aws:datasync:us-east-2:012345678901:agent/agent-2"),
			Status:   datasynctypes.AgentStatusOffline,
		}},
	}, nil).Once()

	lister := DataSyncAgentLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*DataSyncAgent)
	a.Equal("ONLINE", first.Status)
	a.Equal("2", *first.Version)
	a.Equal("arn:aws:datasync:us-east-2:012345678901:agent/agent-2", resources[1].(*DataSyncAgent).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataSyncAgent_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDataSyncClient)
	arn := "arn:aws:datasync:us-east-2:012345678901:agent/agent-1"

	mockSvc.On("DeleteAgent", mock.Anything, &datasync.DeleteAgentInput{
		AgentArn: ptr.String(arn),
	}).Return(&datasync.DeleteAgentOutput{}, nil).Once()

	r := DataSyncAgent{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DataSyncAgent_Properties(t *testing.T) {
	a := assert.New(t)

	r := DataSyncAgent{
		ARN:     ptr.String("arn:aws:datasync:us-east-2:012345678901:agent/agent-1"),
		Name:    ptr.String("on-prem"),
		Status:  "OFFLINE",
		Version: ptr.String("2"),
	}

	props := r.Properties()
	a.Equal("on-prem", props.Get("Name"))
	a.Equal("OFFLINE", props.Get("Status"))
	a.Equal("2", props.Get("Version"))
	a.Equal("on-prem", r.String())
}
