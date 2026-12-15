package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/pcaconnectorad"
	pcaconnectoradtypes "github.com/aws/aws-sdk-go-v2/service/pcaconnectorad/types"
)

type mockPCAConnectorADTemplateClient struct {
	mock.Mock
}

func (m *mockPCAConnectorADTemplateClient) ListConnectors(ctx context.Context,
	params *pcaconnectorad.ListConnectorsInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListConnectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListConnectorsOutput), args.Error(1)
}

func (m *mockPCAConnectorADTemplateClient) ListTemplates(ctx context.Context,
	params *pcaconnectorad.ListTemplatesInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListTemplatesOutput), args.Error(1)
}

func (m *mockPCAConnectorADTemplateClient) ListTagsForResource(ctx context.Context,
	params *pcaconnectorad.ListTagsForResourceInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPCAConnectorADTemplateClient) DeleteTemplate(ctx context.Context,
	params *pcaconnectorad.DeleteTemplateInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.DeleteTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.DeleteTemplateOutput), args.Error(1)
}

func Test_Mock_PCAConnectorADTemplate_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPCAConnectorADTemplateClient)

	mockSvc.On("ListConnectors", mock.Anything, mock.Anything).Return(&pcaconnectorad.ListConnectorsOutput{
		Connectors: []pcaconnectoradtypes.ConnectorSummary{
			{Arn: ptr.String("parent-1")},
		},
	}, nil)

	mockSvc.On("ListTemplates", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListTemplatesInput) bool {
		return in.NextToken == nil && ptr.ToString(in.ConnectorArn) == "parent-1"
	})).Return(&pcaconnectorad.ListTemplatesOutput{
		Templates: []pcaconnectoradtypes.TemplateSummary{
			{
				Arn:              ptr.String("arn-1"),
				Name:             ptr.String("name-1"),
				ObjectIdentifier: ptr.String("1.2.3.1"),
				Status:           pcaconnectoradtypes.TemplateStatusActive,
				CreatedAt:        &testTime,
				UpdatedAt:        &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListTemplates", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListTemplatesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&pcaconnectorad.ListTemplatesOutput{
		Templates: []pcaconnectoradtypes.TemplateSummary{
			{
				Arn:              ptr.String("arn-2"),
				Name:             ptr.String("name-2"),
				ObjectIdentifier: ptr.String("1.2.3.2"),
				Status:           pcaconnectoradtypes.TemplateStatusActive,
				CreatedAt:        &testTime,
				UpdatedAt:        &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &pcaconnectorad.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&pcaconnectorad.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &pcaconnectorad.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&pcaconnectorad.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	lister := PCAConnectorADTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PCAConnectorADTemplate)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("parent-1", ptr.ToString(first.ConnectorARN))
	a.Equal("1.2.3.1", ptr.ToString(first.ObjectIdentifier))
	a.Equal(string(pcaconnectoradtypes.TemplateStatusActive), first.Status)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PCAConnectorADTemplate)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PCAConnectorADTemplate_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPCAConnectorADTemplateClient)

	resource := PCAConnectorADTemplate{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteTemplate", mock.Anything, &pcaconnectorad.DeleteTemplateInput{
		TemplateArn: resource.ARN,
	}).Return(&pcaconnectorad.DeleteTemplateOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PCAConnectorADTemplate_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PCAConnectorADTemplate{
		ARN:              ptr.String("arn-1"),
		Name:             ptr.String("name-1"),
		ConnectorARN:     ptr.String("parent-1"),
		ObjectIdentifier: ptr.String("1.2.3.1"),
		Status:           string(pcaconnectoradtypes.TemplateStatusActive),
		CreatedAt:        &testTime,
		UpdatedAt:        &testTime,
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal("parent-1", props.Get("ConnectorARN"))
	a.Equal("1.2.3.1", props.Get("ObjectIdentifier"))
	a.Equal(string(pcaconnectoradtypes.TemplateStatusActive), props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PCAConnectorADTemplate_String(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADTemplate{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PCAConnectorADTemplate_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PCAConnectorADTemplate
		expectErr bool
	}{
		{
			name:      "PCAConnectorADTemplate active",
			resource:  PCAConnectorADTemplate{Status: string(pcaconnectoradtypes.TemplateStatusActive)},
			expectErr: false,
		},
		{
			name:      "PCAConnectorADTemplate deleting",
			resource:  PCAConnectorADTemplate{Status: string(pcaconnectoradtypes.TemplateStatusDeleting)},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
