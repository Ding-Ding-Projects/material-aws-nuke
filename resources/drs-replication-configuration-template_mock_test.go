package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/drs"
	drstypes "github.com/aws/aws-sdk-go-v2/service/drs/types"
)

type mockDRSReplicationConfigurationTemplateClient struct {
	mock.Mock
}

func (m *mockDRSReplicationConfigurationTemplateClient) DescribeReplicationConfigurationTemplates(ctx context.Context,
	params *drs.DescribeReplicationConfigurationTemplatesInput, _ ...func(*drs.Options),
) (*drs.DescribeReplicationConfigurationTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DescribeReplicationConfigurationTemplatesOutput), args.Error(1)
}

func (m *mockDRSReplicationConfigurationTemplateClient) DeleteReplicationConfigurationTemplate(ctx context.Context,
	params *drs.DeleteReplicationConfigurationTemplateInput, _ ...func(*drs.Options),
) (*drs.DeleteReplicationConfigurationTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DeleteReplicationConfigurationTemplateOutput), args.Error(1)
}

func Test_DRSReplicationConfigurationTemplate_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DRSReplicationConfigurationTemplate{
		ID:   ptr.String("drct-id"),
		ARN:  ptr.String("drct-arn"),
		Tags: map[string]string{"drct-tag": "drct-tag-value"},
	}

	props := r.Properties()

	a.Equal("drct-id", props.Get("ID"))
	a.Equal("drct-arn", props.Get("ARN"))
	a.Equal("drct-tag-value", props.Get("tag:drct-tag"))
}

func Test_DRSReplicationConfigurationTemplate_String(t *testing.T) {
	a := assert.New(t)

	r := &DRSReplicationConfigurationTemplate{
		ID: ptr.String("drct-id-string"),
	}

	a.Equal("drct-id-string", r.String())
}

func Test_Mock_DRSReplicationConfigurationTemplate_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSReplicationConfigurationTemplateClient)

	r := &DRSReplicationConfigurationTemplate{
		svc: mockSvc,
		ID:  ptr.String("drct-id-remove"),
	}

	mockSvc.On("DeleteReplicationConfigurationTemplate", mock.Anything, &drs.DeleteReplicationConfigurationTemplateInput{
		ReplicationConfigurationTemplateID: ptr.String("drct-id-remove"),
	}).Return(&drs.DeleteReplicationConfigurationTemplateOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSReplicationConfigurationTemplate_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "drct-tag"
	tagValue := "drct-tag-value"

	mockSvc := new(mockDRSReplicationConfigurationTemplateClient)

	firstPage := mock.MatchedBy(func(in *drs.DescribeReplicationConfigurationTemplatesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *drs.DescribeReplicationConfigurationTemplatesInput) bool {
		return aws.ToString(in.NextToken) == "drct-page-2"
	})

	page1 := &drs.DescribeReplicationConfigurationTemplatesOutput{
		Items: []drstypes.ReplicationConfigurationTemplate{
			{
				ReplicationConfigurationTemplateID: ptr.String("drct-id-0"),
				Arn:                                ptr.String("drct-arn-0"),
				Tags:                               map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("drct-page-2"),
	}
	mockSvc.On("DescribeReplicationConfigurationTemplates", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &drs.DescribeReplicationConfigurationTemplatesOutput{
		Items: []drstypes.ReplicationConfigurationTemplate{
			{
				ReplicationConfigurationTemplateID: ptr.String("drct-id-1"),
				Arn:                                ptr.String("drct-arn-1"),
				Tags:                               map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("DescribeReplicationConfigurationTemplates", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DRSReplicationConfigurationTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DRSReplicationConfigurationTemplate)
	a.Equal("drct-id-0", aws.ToString(r.ID))
	a.Equal("drct-arn-0", aws.ToString(r.ARN))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DRSReplicationConfigurationTemplate)
	a.Equal("drct-id-1", aws.ToString(r.ID))
	a.Equal("drct-arn-1", aws.ToString(r.ARN))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSReplicationConfigurationTemplate_List_NotInitialized(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSReplicationConfigurationTemplateClient)

	notInitialized := &drstypes.UninitializedAccountException{Message: ptr.String("not initialized")}
	mockSvc.On("DescribeReplicationConfigurationTemplates", mock.Anything, mock.Anything).Return(
		(*drs.DescribeReplicationConfigurationTemplatesOutput)(nil), notInitialized).Once()

	lister := DRSReplicationConfigurationTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Empty(resources)
	mockSvc.AssertExpectations(t)
}
