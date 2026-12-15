package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/emrcontainers"
	emrcontainerstypes "github.com/aws/aws-sdk-go-v2/service/emrcontainers/types"
)

type mockEMRContainersSecurityConfigurationClient struct {
	mock.Mock
}

func (m *mockEMRContainersSecurityConfigurationClient) ListSecurityConfigurations(ctx context.Context,
	params *emrcontainers.ListSecurityConfigurationsInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.ListSecurityConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.ListSecurityConfigurationsOutput), args.Error(1)
}

func (m *mockEMRContainersSecurityConfigurationClient) DeleteSecurityConfiguration(ctx context.Context,
	params *emrcontainers.DeleteSecurityConfigurationInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.DeleteSecurityConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.DeleteSecurityConfigurationOutput), args.Error(1)
}

func Test_EMRContainersSecurityConfiguration_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EMRContainersSecurityConfiguration{
		ID:        ptr.String("ecsc-id"),
		ARN:       ptr.String("ecsc-arn"),
		Name:      ptr.String("ecsc-name"),
		CreatedAt: &now,
		Tags:      map[string]string{"ecsc-tag": "ecsc-tag-value"},
	}

	props := r.Properties()

	a.Equal("ecsc-id", props.Get("ID"))
	a.Equal("ecsc-arn", props.Get("ARN"))
	a.Equal("ecsc-name", props.Get("Name"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ecsc-tag-value", props.Get("tag:ecsc-tag"))
}

func Test_EMRContainersSecurityConfiguration_String(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersSecurityConfiguration{
		Name: ptr.String("ecsc-name-string"),
	}

	a.Equal("ecsc-name-string", r.String())
}

func Test_Mock_EMRContainersSecurityConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEMRContainersSecurityConfigurationClient)

	r := &EMRContainersSecurityConfiguration{
		svc: mockSvc,
		ID:  ptr.String("ecsc-id-remove"),
	}

	mockSvc.On("DeleteSecurityConfiguration", mock.Anything, &emrcontainers.DeleteSecurityConfigurationInput{
		Id: ptr.String("ecsc-id-remove"),
	}).Return(&emrcontainers.DeleteSecurityConfigurationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EMRContainersSecurityConfiguration_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ecsc-tag"
	tagValue := "ecsc-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEMRContainersSecurityConfigurationClient)

	firstPage := mock.MatchedBy(func(in *emrcontainers.ListSecurityConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *emrcontainers.ListSecurityConfigurationsInput) bool {
		return aws.ToString(in.NextToken) == "ecsc-page-2"
	})

	page1 := &emrcontainers.ListSecurityConfigurationsOutput{
		SecurityConfigurations: []emrcontainerstypes.SecurityConfiguration{
			{
				Id:        ptr.String("ecsc-id-0"),
				Arn:       ptr.String("ecsc-arn-0"),
				Name:      ptr.String("ecsc-name-0"),
				CreatedAt: &now,
				Tags:      map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("ecsc-page-2"),
	}
	mockSvc.On("ListSecurityConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &emrcontainers.ListSecurityConfigurationsOutput{
		SecurityConfigurations: []emrcontainerstypes.SecurityConfiguration{
			{
				Id:        ptr.String("ecsc-id-1"),
				Arn:       ptr.String("ecsc-arn-1"),
				Name:      ptr.String("ecsc-name-1"),
				CreatedAt: &now,
				Tags:      map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("ListSecurityConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := EMRContainersSecurityConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EMRContainersSecurityConfiguration)
	a.Equal("ecsc-id-0", aws.ToString(r.ID))
	a.Equal("ecsc-arn-0", aws.ToString(r.ARN))
	a.Equal("ecsc-name-0", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EMRContainersSecurityConfiguration)
	a.Equal("ecsc-id-1", aws.ToString(r.ID))
	a.Equal("ecsc-arn-1", aws.ToString(r.ARN))
	a.Equal("ecsc-name-1", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
