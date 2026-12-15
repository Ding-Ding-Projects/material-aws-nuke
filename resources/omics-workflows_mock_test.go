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

func Test_Mock_OmicsWorkflow_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("ListWorkflows", mock.Anything, mock.MatchedBy(func(in *omics.ListWorkflowsInput) bool {
		return in.Type == omicstypes.WorkflowTypePrivate && in.StartingToken == nil
	})).Return(&omics.ListWorkflowsOutput{
		Items: []omicstypes.WorkflowListItem{{
			Id:     ptr.String("wf-1"),
			Name:   ptr.String("align"),
			Type:   omicstypes.WorkflowTypePrivate,
			Status: omicstypes.WorkflowStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListWorkflows", mock.Anything, mock.MatchedBy(func(in *omics.ListWorkflowsInput) bool {
		return in.StartingToken != nil && *in.StartingToken == mockNextPageToken
	})).Return(&omics.ListWorkflowsOutput{
		Items: []omicstypes.WorkflowListItem{{
			Id:   ptr.String("wf-2"),
			Type: omicstypes.WorkflowType("READY2RUN"),
		}},
	}, nil).Once()

	lister := OmicsWorkflowLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("align", resources[0].(*OmicsWorkflow).String())
	a.Nil(resources[0].(*OmicsWorkflow).Filter())
	a.Equal("wf-2", resources[1].(*OmicsWorkflow).String())
	a.NotNil(resources[1].(*OmicsWorkflow).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_OmicsWorkflow_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOmicsClient)

	mockSvc.On("DeleteWorkflow", mock.Anything, &omics.DeleteWorkflowInput{
		Id: ptr.String("wf-1"),
	}).Return(&omics.DeleteWorkflowOutput{}, nil).Once()

	r := OmicsWorkflow{svc: mockSvc, ID: ptr.String("wf-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_OmicsWorkflow_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := OmicsWorkflow{ID: ptr.String("wf-1"), Name: ptr.String("align"), Type: "PRIVATE", Status: "DELETED"}

	props := r.Properties()
	a.Equal("wf-1", props.Get("ID"))
	a.Equal("align", props.Get("Name"))
	a.Equal("PRIVATE", props.Get("Type"))
	a.NotNil(r.Filter())

	r.Status = "ACTIVE"
	a.Nil(r.Filter())
}
