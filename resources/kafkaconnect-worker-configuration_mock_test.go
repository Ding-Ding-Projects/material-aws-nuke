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

type mockKafkaConnectWorkerConfigurationClient struct {
	mock.Mock
}

func (m *mockKafkaConnectWorkerConfigurationClient) ListWorkerConfigurations(ctx context.Context,
	params *kafkaconnect.ListWorkerConfigurationsInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.ListWorkerConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.ListWorkerConfigurationsOutput), args.Error(1)
}

func (m *mockKafkaConnectWorkerConfigurationClient) ListTagsForResource(ctx context.Context,
	params *kafkaconnect.ListTagsForResourceInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockKafkaConnectWorkerConfigurationClient) DeleteWorkerConfiguration(ctx context.Context,
	params *kafkaconnect.DeleteWorkerConfigurationInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.DeleteWorkerConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.DeleteWorkerConfigurationOutput), args.Error(1)
}

func Test_KafkaConnectWorkerConfiguration_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &KafkaConnectWorkerConfiguration{
		ARN:       ptr.String("kcwc-arn"),
		Name:      ptr.String("kcwc-name"),
		State:     "kcwc-state",
		CreatedAt: &now,
		Tags:      map[string]string{"kcwc-tag": "kcwc-tag-value"},
	}

	props := r.Properties()

	a.Equal("kcwc-arn", props.Get("ARN"))
	a.Equal("kcwc-name", props.Get("Name"))
	a.Equal("kcwc-state", props.Get("State"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("kcwc-tag-value", props.Get("tag:kcwc-tag"))
}

func Test_KafkaConnectWorkerConfiguration_String(t *testing.T) {
	a := assert.New(t)

	r := &KafkaConnectWorkerConfiguration{
		Name: ptr.String("kcwc-name-string"),
	}

	a.Equal("kcwc-name-string", r.String())
}

func Test_Mock_KafkaConnectWorkerConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockKafkaConnectWorkerConfigurationClient)

	r := &KafkaConnectWorkerConfiguration{
		svc: mockSvc,
		ARN: ptr.String("kcwc-arn-remove"),
	}

	mockSvc.On("DeleteWorkerConfiguration", mock.Anything, &kafkaconnect.DeleteWorkerConfigurationInput{
		WorkerConfigurationArn: ptr.String("kcwc-arn-remove"),
	}).Return(&kafkaconnect.DeleteWorkerConfigurationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_KafkaConnectWorkerConfiguration_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "kcwc-tag"
	tagValue := "kcwc-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockKafkaConnectWorkerConfigurationClient)

	firstPage := mock.MatchedBy(func(in *kafkaconnect.ListWorkerConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *kafkaconnect.ListWorkerConfigurationsInput) bool {
		return aws.ToString(in.NextToken) == "kcwc-page-2"
	})

	page1 := &kafkaconnect.ListWorkerConfigurationsOutput{
		WorkerConfigurations: []kafkaconnecttypes.WorkerConfigurationSummary{
			{
				WorkerConfigurationArn:   ptr.String("kcwc-arn-0"),
				Name:                     ptr.String("kcwc-name-0"),
				WorkerConfigurationState: "kcwc-state-0",
				CreationTime:             &now,
			},
		},
		NextToken: ptr.String("kcwc-page-2"),
	}
	mockSvc.On("ListWorkerConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &kafkaconnect.ListWorkerConfigurationsOutput{
		WorkerConfigurations: []kafkaconnecttypes.WorkerConfigurationSummary{
			{
				WorkerConfigurationArn:   ptr.String("kcwc-arn-1"),
				Name:                     ptr.String("kcwc-name-1"),
				WorkerConfigurationState: "kcwc-state-1",
				CreationTime:             &now,
			},
		},
	}
	mockSvc.On("ListWorkerConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&kafkaconnect.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := KafkaConnectWorkerConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*KafkaConnectWorkerConfiguration)
	a.Equal("kcwc-arn-0", aws.ToString(r.ARN))
	a.Equal("kcwc-name-0", aws.ToString(r.Name))
	a.Equal("kcwc-state-0", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*KafkaConnectWorkerConfiguration)
	a.Equal("kcwc-arn-1", aws.ToString(r.ARN))
	a.Equal("kcwc-name-1", aws.ToString(r.Name))
	a.Equal("kcwc-state-1", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
