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

type mockKafkaConnectCustomPluginClient struct {
	mock.Mock
}

func (m *mockKafkaConnectCustomPluginClient) ListCustomPlugins(ctx context.Context,
	params *kafkaconnect.ListCustomPluginsInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.ListCustomPluginsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.ListCustomPluginsOutput), args.Error(1)
}

func (m *mockKafkaConnectCustomPluginClient) ListTagsForResource(ctx context.Context,
	params *kafkaconnect.ListTagsForResourceInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockKafkaConnectCustomPluginClient) DeleteCustomPlugin(ctx context.Context,
	params *kafkaconnect.DeleteCustomPluginInput, _ ...func(*kafkaconnect.Options),
) (*kafkaconnect.DeleteCustomPluginOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*kafkaconnect.DeleteCustomPluginOutput), args.Error(1)
}

func Test_KafkaConnectCustomPlugin_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &KafkaConnectCustomPlugin{
		ARN:       ptr.String("kccp-arn"),
		Name:      ptr.String("kccp-name"),
		State:     "kccp-state",
		CreatedAt: &now,
		Tags:      map[string]string{"kccp-tag": "kccp-tag-value"},
	}

	props := r.Properties()

	a.Equal("kccp-arn", props.Get("ARN"))
	a.Equal("kccp-name", props.Get("Name"))
	a.Equal("kccp-state", props.Get("State"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("kccp-tag-value", props.Get("tag:kccp-tag"))
}

func Test_KafkaConnectCustomPlugin_String(t *testing.T) {
	a := assert.New(t)

	r := &KafkaConnectCustomPlugin{
		Name: ptr.String("kccp-name-string"),
	}

	a.Equal("kccp-name-string", r.String())
}

func Test_Mock_KafkaConnectCustomPlugin_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockKafkaConnectCustomPluginClient)

	r := &KafkaConnectCustomPlugin{
		svc: mockSvc,
		ARN: ptr.String("kccp-arn-remove"),
	}

	mockSvc.On("DeleteCustomPlugin", mock.Anything, &kafkaconnect.DeleteCustomPluginInput{
		CustomPluginArn: ptr.String("kccp-arn-remove"),
	}).Return(&kafkaconnect.DeleteCustomPluginOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_KafkaConnectCustomPlugin_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "kccp-tag"
	tagValue := "kccp-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockKafkaConnectCustomPluginClient)

	firstPage := mock.MatchedBy(func(in *kafkaconnect.ListCustomPluginsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *kafkaconnect.ListCustomPluginsInput) bool {
		return aws.ToString(in.NextToken) == "kccp-page-2"
	})

	page1 := &kafkaconnect.ListCustomPluginsOutput{
		CustomPlugins: []kafkaconnecttypes.CustomPluginSummary{
			{
				CustomPluginArn:   ptr.String("kccp-arn-0"),
				Name:              ptr.String("kccp-name-0"),
				CustomPluginState: "kccp-state-0",
				CreationTime:      &now,
			},
		},
		NextToken: ptr.String("kccp-page-2"),
	}
	mockSvc.On("ListCustomPlugins", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &kafkaconnect.ListCustomPluginsOutput{
		CustomPlugins: []kafkaconnecttypes.CustomPluginSummary{
			{
				CustomPluginArn:   ptr.String("kccp-arn-1"),
				Name:              ptr.String("kccp-name-1"),
				CustomPluginState: "kccp-state-1",
				CreationTime:      &now,
			},
		},
	}
	mockSvc.On("ListCustomPlugins", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&kafkaconnect.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := KafkaConnectCustomPluginLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*KafkaConnectCustomPlugin)
	a.Equal("kccp-arn-0", aws.ToString(r.ARN))
	a.Equal("kccp-name-0", aws.ToString(r.Name))
	a.Equal("kccp-state-0", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*KafkaConnectCustomPlugin)
	a.Equal("kccp-arn-1", aws.ToString(r.ARN))
	a.Equal("kccp-name-1", aws.ToString(r.Name))
	a.Equal("kccp-state-1", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
