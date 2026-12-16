package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/s3outposts"
	s3outpoststypes "github.com/aws/aws-sdk-go-v2/service/s3outposts/types"
)

type mockS3OutpostsEndpointClient struct {
	mock.Mock
}

func (m *mockS3OutpostsEndpointClient) ListEndpoints(ctx context.Context, params *s3outposts.ListEndpointsInput,
	_ ...func(*s3outposts.Options)) (*s3outposts.ListEndpointsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*s3outposts.ListEndpointsOutput), args.Error(1)
}

func (m *mockS3OutpostsEndpointClient) DeleteEndpoint(ctx context.Context, params *s3outposts.DeleteEndpointInput,
	_ ...func(*s3outposts.Options)) (*s3outposts.DeleteEndpointOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*s3outposts.DeleteEndpointOutput), args.Error(1)
}

const testS3OutpostsEndpointARN = "arn:aws:s3-outposts:us-east-2:012345678901:outpost/op-01ac5d28a6a232904/endpoint/ec3ndzz7t2jt"

func Test_Mock_S3OutpostsEndpoint_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockS3OutpostsEndpointClient)

	mockSvc.On("ListEndpoints", mock.Anything,
		mock.MatchedBy(func(in *s3outposts.ListEndpointsInput) bool { return in.NextToken == nil })).
		Return(&s3outposts.ListEndpointsOutput{
			Endpoints: []s3outpoststypes.Endpoint{
				{EndpointArn: ptr.String(testS3OutpostsEndpointARN), OutpostsId: ptr.String("op-01ac5d28a6a232904"),
					Status: s3outpoststypes.EndpointStatusAvailable},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListEndpoints", mock.Anything,
		mock.MatchedBy(func(in *s3outposts.ListEndpointsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&s3outposts.ListEndpointsOutput{
			Endpoints: []s3outpoststypes.Endpoint{
				{EndpointArn: ptr.String("arn:aws:s3-outposts:us-east-2:012345678901:outpost/op-2/endpoint/ep2"),
					OutpostsId: ptr.String("op-2"), Status: s3outpoststypes.EndpointStatusDeleting},
			},
		}, nil).Once()

	lister := S3OutpostsEndpointLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*S3OutpostsEndpoint)
	a.Equal("ec3ndzz7t2jt", *first.ID)
	a.Equal(testS3OutpostsEndpointARN, first.String())
	a.Nil(first.Filter())
	a.Equal("ep2", *resources[1].(*S3OutpostsEndpoint).ID)
	a.NotNil(resources[1].(*S3OutpostsEndpoint).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_S3OutpostsEndpoint_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockS3OutpostsEndpointClient)

	mockSvc.On("DeleteEndpoint", mock.Anything, &s3outposts.DeleteEndpointInput{
		EndpointId: ptr.String("ec3ndzz7t2jt"),
		OutpostId:  ptr.String("op-01ac5d28a6a232904"),
	}).Return(&s3outposts.DeleteEndpointOutput{}, nil)

	r := S3OutpostsEndpoint{svc: mockSvc, ID: ptr.String("ec3ndzz7t2jt"), ARN: ptr.String(testS3OutpostsEndpointARN),
		OutpostID: ptr.String("op-01ac5d28a6a232904")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_S3OutpostsEndpoint_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := S3OutpostsEndpoint{
		ID:           ptr.String("ec3ndzz7t2jt"),
		ARN:          ptr.String(testS3OutpostsEndpointARN),
		OutpostID:    ptr.String("op-01ac5d28a6a232904"),
		Status:       "Available",
		AccessType:   "Private",
		CidrBlock:    ptr.String("198.51.100.0/24"),
		VpcID:        ptr.String("vpc-1"),
		SubnetID:     ptr.String("subnet-1"),
		CreationTime: &now,
	}

	props := r.Properties()
	a.Equal("ec3ndzz7t2jt", props.Get("ID"))
	a.Equal(testS3OutpostsEndpointARN, props.Get("ARN"))
	a.Equal("op-01ac5d28a6a232904", props.Get("OutpostID"))
	a.Equal("Available", props.Get("Status"))
	a.Equal("Private", props.Get("AccessType"))
	a.Equal("198.51.100.0/24", props.Get("CidrBlock"))
	a.Equal("vpc-1", props.Get("VpcID"))
	a.Equal("subnet-1", props.Get("SubnetID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationTime"))
	a.Equal(testS3OutpostsEndpointARN, r.String())
}

func Test_Mock_S3OutpostsEndpoint_Filter(t *testing.T) {
	a := assert.New(t)

	a.Nil((&S3OutpostsEndpoint{ID: ptr.String("ep"), Status: "Available"}).Filter())
	a.NotNil((&S3OutpostsEndpoint{ID: ptr.String("ep"), Status: "Deleting"}).Filter())
	a.NotNil((&S3OutpostsEndpoint{Status: "Available"}).Filter())
	a.Nil(s3OutpostsEndpointID(ptr.String("not-an-endpoint-arn")))
}
