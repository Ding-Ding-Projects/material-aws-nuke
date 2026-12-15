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

type mockPCAConnectorADConnectorClient struct {
	mock.Mock
}

func (m *mockPCAConnectorADConnectorClient) ListConnectors(ctx context.Context,
	params *pcaconnectorad.ListConnectorsInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListConnectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListConnectorsOutput), args.Error(1)
}

func (m *mockPCAConnectorADConnectorClient) ListTagsForResource(ctx context.Context,
	params *pcaconnectorad.ListTagsForResourceInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPCAConnectorADConnectorClient) DeleteConnector(ctx context.Context,
	params *pcaconnectorad.DeleteConnectorInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.DeleteConnectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.DeleteConnectorOutput), args.Error(1)
}

func Test_Mock_PCAConnectorADConnector_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPCAConnectorADConnectorClient)

	mockSvc.On("ListConnectors", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListConnectorsInput) bool {
		return in.NextToken == nil
	})).Return(&pcaconnectorad.ListConnectorsOutput{
		Connectors: []pcaconnectoradtypes.ConnectorSummary{
			{
				Arn:                     ptr.String("arn-1"),
				DirectoryId:             ptr.String("directoryid-1"),
				CertificateAuthorityArn: ptr.String("certificateauthorityarn-1"),
				Status:                  pcaconnectoradtypes.ConnectorStatusActive,
				CreatedAt:               &testTime,
				UpdatedAt:               &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListConnectors", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListConnectorsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&pcaconnectorad.ListConnectorsOutput{
		Connectors: []pcaconnectoradtypes.ConnectorSummary{
			{
				Arn:                     ptr.String("arn-2"),
				DirectoryId:             ptr.String("directoryid-2"),
				CertificateAuthorityArn: ptr.String("certificateauthorityarn-2"),
				Status:                  pcaconnectoradtypes.ConnectorStatusActive,
				CreatedAt:               &testTime,
				UpdatedAt:               &testTime,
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

	lister := PCAConnectorADConnectorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PCAConnectorADConnector)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("directoryid-1", ptr.ToString(first.DirectoryID))
	a.Equal("certificateauthorityarn-1", ptr.ToString(first.CertificateAuthorityARN))
	a.Equal(string(pcaconnectoradtypes.ConnectorStatusActive), first.Status)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PCAConnectorADConnector)
	a.Equal("arn-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PCAConnectorADConnector_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPCAConnectorADConnectorClient)

	resource := PCAConnectorADConnector{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteConnector", mock.Anything, &pcaconnectorad.DeleteConnectorInput{
		ConnectorArn: resource.ARN,
	}).Return(&pcaconnectorad.DeleteConnectorOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PCAConnectorADConnector_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PCAConnectorADConnector{
		ARN:                     ptr.String("arn-1"),
		DirectoryID:             ptr.String("directoryid-1"),
		CertificateAuthorityARN: ptr.String("certificateauthorityarn-1"),
		Status:                  string(pcaconnectoradtypes.ConnectorStatusActive),
		CreatedAt:               &testTime,
		UpdatedAt:               &testTime,
		Tags:                    map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("directoryid-1", props.Get("DirectoryID"))
	a.Equal("certificateauthorityarn-1", props.Get("CertificateAuthorityARN"))
	a.Equal(string(pcaconnectoradtypes.ConnectorStatusActive), props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PCAConnectorADConnector_String(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADConnector{
		ARN: ptr.String("arn-1"),
	}

	a.Equal("arn-1", resource.String())
}

func Test_PCAConnectorADConnector_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PCAConnectorADConnector
		expectErr bool
	}{
		{
			name:      "PCAConnectorADConnector active",
			resource:  PCAConnectorADConnector{Status: string(pcaconnectoradtypes.ConnectorStatusActive)},
			expectErr: false,
		},
		{
			name:      "PCAConnectorADConnector deleting",
			resource:  PCAConnectorADConnector{Status: string(pcaconnectoradtypes.ConnectorStatusDeleting)},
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

func Test_PCAConnectorADConnector_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADConnector{}
	a.Equal([]string{
		PCAConnectorADTemplateResource,
	}, resource.DependsOn())
}
