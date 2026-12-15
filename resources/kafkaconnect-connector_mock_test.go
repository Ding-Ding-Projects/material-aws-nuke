package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafkaconnect"
	kafkaconnecttypes "github.com/aws/aws-sdk-go-v2/service/kafkaconnect/types"
)

type mockKafkaConnectConnectorClient struct {
	mock.Mock
}

func (m *mockKafkaConnectConnectorClient) ListConnectors(ctx context.Context,
	params *kafkaconnect.ListConnectorsInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.ListConnectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.ListConnectorsOutput), args.Error(1)
}

func (m *mockKafkaConnectConnectorClient) ListTagsForResource(ctx context.Context,
	params *kafkaconnect.ListTagsForResourceInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockKafkaConnectConnectorClient) DeleteConnector(ctx context.Context,
	params *kafkaconnect.DeleteConnectorInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.DeleteConnectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.DeleteConnectorOutput), args.Error(1)
}

func Test_KafkaConnectConnector_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &KafkaConnectConnector{
		ARN:            ptr.String("kcc-arn"),
		Name:           ptr.String("kcc-name"),
		State:          "kcc-state",
		CurrentVersion: ptr.String("kcc-current-version"),
		CreatedAt:      &now,
		Tags:           map[string]string{"kcc-tag": "kcc-tag-value"},
	}

	props := r.Properties()

	a.Equal("kcc-arn", props.Get("ARN"))
	a.Equal("kcc-name", props.Get("Name"))
	a.Equal("kcc-state", props.Get("State"))
	a.Equal("kcc-current-version", props.Get("CurrentVersion"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("kcc-tag-value", props.Get("tag:kcc-tag"))
}

func Test_KafkaConnectConnector_String(t *testing.T) {
	a := assert.New(t)

	r := &KafkaConnectConnector{
		Name: ptr.String("kcc-name-string"),
	}

	a.Equal("kcc-name-string", r.String())
}

func Test_Mock_KafkaConnectConnector_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockKafkaConnectConnectorClient)

	r := &KafkaConnectConnector{
		svc:            mockSvc,
		ARN:            ptr.String("kcc-arn-remove"),
		CurrentVersion: ptr.String("kcc-current-version-remove"),
	}

	mockSvc.On("DeleteConnector", mock.Anything, &kafkaconnect.DeleteConnectorInput{
		ConnectorArn:   ptr.String("kcc-arn-remove"),
		CurrentVersion: ptr.String("kcc-current-version-remove"),
	}).Return(&kafkaconnect.DeleteConnectorOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_KafkaConnectConnector_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "kcc-tag"
	tagValue := "kcc-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockKafkaConnectConnectorClient)

	firstPage := mock.MatchedBy(func(in *kafkaconnect.ListConnectorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *kafkaconnect.ListConnectorsInput) bool {
		return aws.ToString(in.NextToken) == "kcc-page-2"
	})

	page1 := &kafkaconnect.ListConnectorsOutput{
		Connectors: []kafkaconnecttypes.ConnectorSummary{
			{
				ConnectorArn:   ptr.String("kcc-arn-0"),
				ConnectorName:  ptr.String("kcc-name-0"),
				ConnectorState: "kcc-state-0",
				CurrentVersion: ptr.String("kcc-current-version-0"),
				CreationTime:   &now,
			},
		},
		NextToken: ptr.String("kcc-page-2"),
	}
	mockSvc.On("ListConnectors", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &kafkaconnect.ListConnectorsOutput{
		Connectors: []kafkaconnecttypes.ConnectorSummary{
			{
				ConnectorArn:   ptr.String("kcc-arn-1"),
				ConnectorName:  ptr.String("kcc-name-1"),
				ConnectorState: "kcc-state-1",
				CurrentVersion: ptr.String("kcc-current-version-1"),
				CreationTime:   &now,
			},
		},
	}
	mockSvc.On("ListConnectors", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&kafkaconnect.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := KafkaConnectConnectorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*KafkaConnectConnector)
	a.Equal("kcc-arn-0", aws.ToString(r.ARN))
	a.Equal("kcc-name-0", aws.ToString(r.Name))
	a.Equal("kcc-state-0", r.State)
	a.Equal("kcc-current-version-0", aws.ToString(r.CurrentVersion))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*KafkaConnectConnector)
	a.Equal("kcc-arn-1", aws.ToString(r.ARN))
	a.Equal("kcc-name-1", aws.ToString(r.Name))
	a.Equal("kcc-state-1", r.State)
	a.Equal("kcc-current-version-1", aws.ToString(r.CurrentVersion))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
