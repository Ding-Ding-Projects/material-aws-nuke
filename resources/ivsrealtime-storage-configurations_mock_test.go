package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"
	ivsrealtimetypes "github.com/aws/aws-sdk-go-v2/service/ivsrealtime/types"
)

func Test_Mock_IVSRealTimeStorageConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("ListStorageConfigurations", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListStorageConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivsrealtime.ListStorageConfigurationsOutput{
		StorageConfigurations: []ivsrealtimetypes.StorageConfigurationSummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
			S3:   &ivsrealtimetypes.S3StorageConfiguration{BucketName: ptr.String("recordings")},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListStorageConfigurations", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListStorageConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivsrealtime.ListStorageConfigurationsOutput{
		StorageConfigurations: []ivsrealtimetypes.StorageConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSRealTimeStorageConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRealTimeStorageConfiguration)
	second := resources[1].(*IVSRealTimeStorageConfiguration)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	a.Equal("recordings", *first.BucketName)
	a.Nil(second.BucketName)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRealTimeStorageConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("DeleteStorageConfiguration", mock.Anything, &ivsrealtime.DeleteStorageConfigurationInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivsrealtime.DeleteStorageConfigurationOutput{}, nil).Once()

	r := IVSRealTimeStorageConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRealTimeStorageConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRealTimeStorageConfiguration{
		ARN:        ptr.String("arn-1"),
		Name:       ptr.String("first"),
		Tags:       map[string]string{"Environment": "test"},
		BucketName: ptr.String("recordings"),
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("first", props.Get("Name"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("recordings", props.Get("BucketName"))
	a.Equal("first", r.String())
}
