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

func Test_Mock_DataSyncLocation_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDataSyncClient)

	mockSvc.On("ListLocations", mock.Anything, mock.MatchedBy(func(in *datasync.ListLocationsInput) bool {
		return in.NextToken == nil
	})).Return(&datasync.ListLocationsOutput{
		Locations: []datasynctypes.LocationListEntry{{
			LocationArn: ptr.String("arn:aws:datasync:us-east-2:012345678901:location/loc-1"),
			LocationUri: ptr.String("s3://bucket/prefix/"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListLocations", mock.Anything, mock.MatchedBy(func(in *datasync.ListLocationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&datasync.ListLocationsOutput{
		Locations: []datasynctypes.LocationListEntry{{
			LocationArn: ptr.String("arn:aws:datasync:us-east-2:012345678901:location/loc-2"),
			LocationUri: ptr.String("nfs://192.0.2.10/export/"),
		}},
	}, nil).Once()

	lister := DataSyncLocationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("nfs://192.0.2.10/export/", *resources[1].(*DataSyncLocation).URI)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataSyncLocation_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDataSyncClient)
	arn := "arn:aws:datasync:us-east-2:012345678901:location/loc-1"

	mockSvc.On("DeleteLocation", mock.Anything, &datasync.DeleteLocationInput{
		LocationArn: ptr.String(arn),
	}).Return(&datasync.DeleteLocationOutput{}, nil).Once()

	r := DataSyncLocation{svc: mockSvc, ARN: ptr.String(arn)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DataSyncLocation_Properties(t *testing.T) {
	a := assert.New(t)
	arn := "arn:aws:datasync:us-east-2:012345678901:location/loc-1"

	r := DataSyncLocation{ARN: ptr.String(arn), URI: ptr.String("s3://bucket/prefix/")}

	props := r.Properties()
	a.Equal(arn, props.Get("ARN"))
	a.Equal("s3://bucket/prefix/", props.Get("URI"))
	a.Equal(arn, r.String())
}
