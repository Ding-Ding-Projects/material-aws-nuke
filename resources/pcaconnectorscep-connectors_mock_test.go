package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/pcaconnectorscep"
	pcaconnectorsceptypes "github.com/aws/aws-sdk-go-v2/service/pcaconnectorscep/types"
)

type mockPCAConnectorSCEPConnectorClient struct {
	mock.Mock
}

func (m *mockPCAConnectorSCEPConnectorClient) ListConnectors(ctx context.Context,
	params *pcaconnectorscep.ListConnectorsInput, _ ...func(*pcaconnectorscep.Options),
) (*pcaconnectorscep.ListConnectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorscep.ListConnectorsOutput), args.Error(1)
}

func (m *mockPCAConnectorSCEPConnectorClient) ListTagsForResource(ctx context.Context,
	params *pcaconnectorscep.ListTagsForResourceInput, _ ...func(*pcaconnectorscep.Options),
) (*pcaconnectorscep.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorscep.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPCAConnectorSCEPConnectorClient) DeleteConnector(ctx context.Context,
	params *pcaconnectorscep.DeleteConnectorInput, _ ...func(*pcaconnectorscep.Options),
) (*pcaconnectorscep.DeleteConnectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorscep.DeleteConnectorOutput), args.Error(1)
}

func Test_Mock_PCAConnectorSCEPConnector_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPCAConnectorSCEPConnectorClient)

	mockSvc.On("ListConnectors", mock.Anything, mock.MatchedBy(func(in *pcaconnectorscep.ListConnectorsInput) bool {
		return in.NextToken == nil
	})).Return(&pcaconnectorscep.ListConnectorsOutput{
		Connectors: []pcaconnectorsceptypes.ConnectorSummary{
			{
				Arn:                     ptr.String("arn-1"),
				Type:                    pcaconnectorsceptypes.ConnectorTypeGeneralPurpose,
				CertificateAuthorityArn: ptr.String("certificateauthorityarn-1"),
				Endpoint:                ptr.String("endpoint-1"),
				Status:                  pcaconnectorsceptypes.ConnectorStatusActive,
				CreatedAt:               &testTime,
				UpdatedAt:               &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListConnectors", mock.Anything, mock.MatchedBy(func(in *pcaconnectorscep.ListConnectorsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&pcaconnectorscep.ListConnectorsOutput{
		Connectors: []pcaconnectorsceptypes.ConnectorSummary{
			{
				Arn:                     ptr.String("arn-2"),
				Type:                    pcaconnectorsceptypes.ConnectorTypeGeneralPurpose,
				CertificateAuthorityArn: ptr.String("certificateauthorityarn-2"),
				Endpoint:                ptr.String("endpoint-2"),
				Status:                  pcaconnectorsceptypes.ConnectorStatusActive,
				CreatedAt:               &testTime,
				UpdatedAt:               &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &pcaconnectorscep.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&pcaconnectorscep.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &pcaconnectorscep.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&pcaconnectorscep.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	lister := PCAConnectorSCEPConnectorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PCAConnectorSCEPConnector)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal(string(pcaconnectorsceptypes.ConnectorTypeGeneralPurpose), first.Type)
	a.Equal("certificateauthorityarn-1", ptr.ToString(first.CertificateAuthorityARN))
	a.Equal("endpoint-1", ptr.ToString(first.Endpoint))
	a.Equal(string(pcaconnectorsceptypes.ConnectorStatusActive), first.Status)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PCAConnectorSCEPConnector)
	a.Equal("arn-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PCAConnectorSCEPConnector_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPCAConnectorSCEPConnectorClient)

	resource := PCAConnectorSCEPConnector{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteConnector", mock.Anything, &pcaconnectorscep.DeleteConnectorInput{
		ConnectorArn: resource.ARN,
	}).Return(&pcaconnectorscep.DeleteConnectorOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PCAConnectorSCEPConnector_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PCAConnectorSCEPConnector{
		ARN:                     ptr.String("arn-1"),
		Type:                    string(pcaconnectorsceptypes.ConnectorTypeGeneralPurpose),
		CertificateAuthorityARN: ptr.String("certificateauthorityarn-1"),
		Endpoint:                ptr.String("endpoint-1"),
		Status:                  string(pcaconnectorsceptypes.ConnectorStatusActive),
		CreatedAt:               &testTime,
		UpdatedAt:               &testTime,
		Tags:                    map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(string(pcaconnectorsceptypes.ConnectorTypeGeneralPurpose), props.Get("Type"))
	a.Equal("certificateauthorityarn-1", props.Get("CertificateAuthorityARN"))
	a.Equal("endpoint-1", props.Get("Endpoint"))
	a.Equal(string(pcaconnectorsceptypes.ConnectorStatusActive), props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PCAConnectorSCEPConnector_String(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorSCEPConnector{
		ARN: ptr.String("arn-1"),
	}

	a.Equal("arn-1", resource.String())
}

func Test_PCAConnectorSCEPConnector_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PCAConnectorSCEPConnector
		expectErr bool
	}{
		{
			name:      "PCAConnectorSCEPConnector active",
			resource:  PCAConnectorSCEPConnector{Status: string(pcaconnectorsceptypes.ConnectorStatusActive)},
			expectErr: false,
		},
		{
			name:      "PCAConnectorSCEPConnector deleting",
			resource:  PCAConnectorSCEPConnector{Status: string(pcaconnectorsceptypes.ConnectorStatusDeleting)},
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
