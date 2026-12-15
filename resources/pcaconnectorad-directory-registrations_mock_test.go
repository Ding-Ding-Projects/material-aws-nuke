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

type mockPCAConnectorADDirectoryRegistrationClient struct {
	mock.Mock
}

func (m *mockPCAConnectorADDirectoryRegistrationClient) ListDirectoryRegistrations(ctx context.Context,
	params *pcaconnectorad.ListDirectoryRegistrationsInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListDirectoryRegistrationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListDirectoryRegistrationsOutput), args.Error(1)
}

func (m *mockPCAConnectorADDirectoryRegistrationClient) ListTagsForResource(ctx context.Context,
	params *pcaconnectorad.ListTagsForResourceInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPCAConnectorADDirectoryRegistrationClient) DeleteDirectoryRegistration(ctx context.Context,
	params *pcaconnectorad.DeleteDirectoryRegistrationInput, _ ...func(*pcaconnectorad.Options),
) (*pcaconnectorad.DeleteDirectoryRegistrationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*pcaconnectorad.DeleteDirectoryRegistrationOutput), args.Error(1)
}

func Test_Mock_PCAConnectorADDirectoryRegistration_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPCAConnectorADDirectoryRegistrationClient)

	mockSvc.On("ListDirectoryRegistrations", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListDirectoryRegistrationsInput) bool {
		return in.NextToken == nil
	})).Return(&pcaconnectorad.ListDirectoryRegistrationsOutput{
		DirectoryRegistrations: []pcaconnectoradtypes.DirectoryRegistrationSummary{
			{
				Arn:         ptr.String("arn-1"),
				DirectoryId: ptr.String("directoryid-1"),
				Status:      pcaconnectoradtypes.DirectoryRegistrationStatusActive,
				CreatedAt:   &testTime,
				UpdatedAt:   &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListDirectoryRegistrations", mock.Anything, mock.MatchedBy(func(in *pcaconnectorad.ListDirectoryRegistrationsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&pcaconnectorad.ListDirectoryRegistrationsOutput{
		DirectoryRegistrations: []pcaconnectoradtypes.DirectoryRegistrationSummary{
			{
				Arn:         ptr.String("arn-2"),
				DirectoryId: ptr.String("directoryid-2"),
				Status:      pcaconnectoradtypes.DirectoryRegistrationStatusActive,
				CreatedAt:   &testTime,
				UpdatedAt:   &testTime,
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

	lister := PCAConnectorADDirectoryRegistrationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PCAConnectorADDirectoryRegistration)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("directoryid-1", ptr.ToString(first.DirectoryID))
	a.Equal(string(pcaconnectoradtypes.DirectoryRegistrationStatusActive), first.Status)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PCAConnectorADDirectoryRegistration)
	a.Equal("directoryid-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PCAConnectorADDirectoryRegistration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPCAConnectorADDirectoryRegistrationClient)

	resource := PCAConnectorADDirectoryRegistration{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteDirectoryRegistration", mock.Anything, &pcaconnectorad.DeleteDirectoryRegistrationInput{
		DirectoryRegistrationArn: resource.ARN,
	}).Return(&pcaconnectorad.DeleteDirectoryRegistrationOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PCAConnectorADDirectoryRegistration_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PCAConnectorADDirectoryRegistration{
		ARN:         ptr.String("arn-1"),
		DirectoryID: ptr.String("directoryid-1"),
		Status:      string(pcaconnectoradtypes.DirectoryRegistrationStatusActive),
		CreatedAt:   &testTime,
		UpdatedAt:   &testTime,
		Tags:        map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("directoryid-1", props.Get("DirectoryID"))
	a.Equal(string(pcaconnectoradtypes.DirectoryRegistrationStatusActive), props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PCAConnectorADDirectoryRegistration_String(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADDirectoryRegistration{
		DirectoryID: ptr.String("directoryid-1"),
	}

	a.Equal("directoryid-1", resource.String())
}

func Test_PCAConnectorADDirectoryRegistration_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PCAConnectorADDirectoryRegistration
		expectErr bool
	}{
		{
			name:      "PCAConnectorADDirectoryRegistration active",
			resource:  PCAConnectorADDirectoryRegistration{Status: string(pcaconnectoradtypes.DirectoryRegistrationStatusActive)},
			expectErr: false,
		},
		{
			name:      "PCAConnectorADDirectoryRegistration deleting",
			resource:  PCAConnectorADDirectoryRegistration{Status: string(pcaconnectoradtypes.DirectoryRegistrationStatusDeleting)},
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

func Test_PCAConnectorADDirectoryRegistration_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PCAConnectorADDirectoryRegistration{}
	a.Equal([]string{
		PCAConnectorADConnectorResource,
		PCAConnectorADServicePrincipalNameResource,
	}, resource.DependsOn())
}
