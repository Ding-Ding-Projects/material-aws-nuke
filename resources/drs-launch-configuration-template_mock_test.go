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

type mockDRSLaunchConfigurationTemplateClient struct {
	mock.Mock
}

func (m *mockDRSLaunchConfigurationTemplateClient) DescribeLaunchConfigurationTemplates(ctx context.Context,
	params *drs.DescribeLaunchConfigurationTemplatesInput, _ ...func(*drs.Options),
) (*drs.DescribeLaunchConfigurationTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DescribeLaunchConfigurationTemplatesOutput), args.Error(1)
}

func (m *mockDRSLaunchConfigurationTemplateClient) DeleteLaunchConfigurationTemplate(ctx context.Context,
	params *drs.DeleteLaunchConfigurationTemplateInput, _ ...func(*drs.Options),
) (*drs.DeleteLaunchConfigurationTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DeleteLaunchConfigurationTemplateOutput), args.Error(1)
}

func Test_DRSLaunchConfigurationTemplate_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DRSLaunchConfigurationTemplate{
		ID:   ptr.String("dlct-id"),
		ARN:  ptr.String("dlct-arn"),
		Tags: map[string]string{"dlct-tag": "dlct-tag-value"},
	}

	props := r.Properties()

	a.Equal("dlct-id", props.Get("ID"))
	a.Equal("dlct-arn", props.Get("ARN"))
	a.Equal("dlct-tag-value", props.Get("tag:dlct-tag"))
}

func Test_DRSLaunchConfigurationTemplate_String(t *testing.T) {
	a := assert.New(t)

	r := &DRSLaunchConfigurationTemplate{
		ID: ptr.String("dlct-id-string"),
	}

	a.Equal("dlct-id-string", r.String())
}

func Test_Mock_DRSLaunchConfigurationTemplate_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSLaunchConfigurationTemplateClient)

	r := &DRSLaunchConfigurationTemplate{
		svc: mockSvc,
		ID:  ptr.String("dlct-id-remove"),
	}

	mockSvc.On("DeleteLaunchConfigurationTemplate", mock.Anything, &drs.DeleteLaunchConfigurationTemplateInput{
		LaunchConfigurationTemplateID: ptr.String("dlct-id-remove"),
	}).Return(&drs.DeleteLaunchConfigurationTemplateOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSLaunchConfigurationTemplate_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dlct-tag"
	tagValue := "dlct-tag-value"

	mockSvc := new(mockDRSLaunchConfigurationTemplateClient)

	firstPage := mock.MatchedBy(func(in *drs.DescribeLaunchConfigurationTemplatesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *drs.DescribeLaunchConfigurationTemplatesInput) bool {
		return aws.ToString(in.NextToken) == "dlct-page-2"
	})

	page1 := &drs.DescribeLaunchConfigurationTemplatesOutput{
		Items: []drstypes.LaunchConfigurationTemplate{
			{
				LaunchConfigurationTemplateID: ptr.String("dlct-id-0"),
				Arn:                           ptr.String("dlct-arn-0"),
				Tags:                          map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("dlct-page-2"),
	}
	mockSvc.On("DescribeLaunchConfigurationTemplates", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &drs.DescribeLaunchConfigurationTemplatesOutput{
		Items: []drstypes.LaunchConfigurationTemplate{
			{
				LaunchConfigurationTemplateID: ptr.String("dlct-id-1"),
				Arn:                           ptr.String("dlct-arn-1"),
				Tags:                          map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("DescribeLaunchConfigurationTemplates", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DRSLaunchConfigurationTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DRSLaunchConfigurationTemplate)
	a.Equal("dlct-id-0", aws.ToString(r.ID))
	a.Equal("dlct-arn-0", aws.ToString(r.ARN))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DRSLaunchConfigurationTemplate)
	a.Equal("dlct-id-1", aws.ToString(r.ID))
	a.Equal("dlct-arn-1", aws.ToString(r.ARN))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSLaunchConfigurationTemplate_List_NotInitialized(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSLaunchConfigurationTemplateClient)

	notInitialized := &drstypes.UninitializedAccountException{Message: ptr.String("not initialized")}
	mockSvc.On("DescribeLaunchConfigurationTemplates", mock.Anything, mock.Anything).Return(
		(*drs.DescribeLaunchConfigurationTemplatesOutput)(nil), notInitialized).Once()

	lister := DRSLaunchConfigurationTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Empty(resources)
	mockSvc.AssertExpectations(t)
}
