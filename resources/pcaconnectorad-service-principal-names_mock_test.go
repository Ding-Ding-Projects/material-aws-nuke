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

type mockPCAConnectorADServicePrincipalNameClient struct {
	mock.Mock
}

func (m *mockPCAConnectorADServicePrincipalNameClient) ListDirectoryRegistrations(ctx context.Context,
	params *pcaconnectorad.ListDirectoryRegistrationsInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListDirectoryRegistrationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListDirectoryRegistrationsOutput), args.Error(1)
}

func (m *mockPCAConnectorADServicePrincipalNameClient) ListServicePrincipalNames(ctx context.Context,
	params *pcaconnectorad.ListServicePrincipalNamesInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListServicePrincipalNamesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListServicePrincipalNamesOutput), args.Error(1)
}

func (m *mockPCAConnectorADServicePrincipalNameClient) DeleteServicePrincipalName(ctx context.Context,
	params *pcaconnectorad.DeleteServicePrincipalNameInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.DeleteServicePrincipalNameOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.DeleteServicePrincipalNameOutput), args.Error(1)
}

func Test_Mock_PCAConnectorADServicePrincipalName_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPCAConnectorADServicePrincipalNameClient)

	mockSvc.On("ListDirectoryRegistrations", mock.Anything, mock.Anything).Return(&pcaconnectorad.ListDirectoryRegistrationsOutput{
		DirectoryRegistrations: []pcaconnectoradtypes.DirectoryRegistrationSummary{
			{Arn: ptr.String("parent-1")},
		},
	}, nil)

	mockSvc.On("ListServicePrincipalNames", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListServicePrincipalNamesInput) bool {
		return in.NextToken == nil && ptr.ToString(in.DirectoryRegistrationArn) == "parent-1"
	})).Return(&pcaconnectorad.ListServicePrincipalNamesOutput{
		ServicePrincipalNames: []pcaconnectoradtypes.ServicePrincipalNameSummary{
			{
				ConnectorArn: ptr.String("connectorarn-1"),
				Status:       pcaconnectoradtypes.ServicePrincipalNameStatusActive,
				CreatedAt:    &testTime,
				UpdatedAt:    &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListServicePrincipalNames", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListServicePrincipalNamesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&pcaconnectorad.ListServicePrincipalNamesOutput{
		ServicePrincipalNames: []pcaconnectoradtypes.ServicePrincipalNameSummary{
			{
				ConnectorArn: ptr.String("connectorarn-2"),
				Status:       pcaconnectoradtypes.ServicePrincipalNameStatusActive,
				CreatedAt:    &testTime,
				UpdatedAt:    &testTime,
			},
		},
	}, nil).Once()

	lister := PCAConnectorADServicePrincipalNameLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PCAConnectorADServicePrincipalName)
	a.Equal("connectorarn-1", ptr.ToString(first.ConnectorARN))
	a.Equal("parent-1", ptr.ToString(first.DirectoryRegistrationARN))
	a.Equal(string(pcaconnectoradtypes.ServicePrincipalNameStatusActive), first.Status)

	second := resources[1].(*PCAConnectorADServicePrincipalName)
	a.Equal("connectorarn-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PCAConnectorADServicePrincipalName_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPCAConnectorADServicePrincipalNameClient)

	resource := PCAConnectorADServicePrincipalName{
		svc:                      mockSvc,
		ConnectorARN:             ptr.String("connectorarn-1"),
		DirectoryRegistrationARN: ptr.String("parent-1"),
	}

	mockSvc.On("DeleteServicePrincipalName", mock.Anything, &pcaconnectorad.DeleteServicePrincipalNameInput{
		ConnectorArn:             resource.ConnectorARN,
		DirectoryRegistrationArn: resource.DirectoryRegistrationARN,
	}).Return(&pcaconnectorad.DeleteServicePrincipalNameOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PCAConnectorADServicePrincipalName_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PCAConnectorADServicePrincipalName{
		ConnectorARN:             ptr.String("connectorarn-1"),
		DirectoryRegistrationARN: ptr.String("parent-1"),
		Status:                   string(pcaconnectoradtypes.ServicePrincipalNameStatusActive),
		CreatedAt:                &testTime,
		UpdatedAt:                &testTime,
	}

	props := resource.Properties()
	a.Equal("connectorarn-1", props.Get("ConnectorARN"))
	a.Equal("parent-1", props.Get("DirectoryRegistrationARN"))
	a.Equal(string(pcaconnectoradtypes.ServicePrincipalNameStatusActive), props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
}

func Test_PCAConnectorADServicePrincipalName_String(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADServicePrincipalName{
		ConnectorARN: ptr.String("connectorarn-1"),
	}

	a.Equal("connectorarn-1", resource.String())
}

func Test_PCAConnectorADServicePrincipalName_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PCAConnectorADServicePrincipalName
		expectErr bool
	}{
		{
			name:      "PCAConnectorADServicePrincipalName active",
			resource:  PCAConnectorADServicePrincipalName{Status: string(pcaconnectoradtypes.ServicePrincipalNameStatusActive)},
			expectErr: false,
		},
		{
			name:      "PCAConnectorADServicePrincipalName deleting",
			resource:  PCAConnectorADServicePrincipalName{Status: string(pcaconnectoradtypes.ServicePrincipalNameStatusDeleting)},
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

func Test_PCAConnectorADServicePrincipalName_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADServicePrincipalName{}
	a.Equal([]string{
		PCAConnectorADConnectorResource,
	}, resource.DependsOn())
}
