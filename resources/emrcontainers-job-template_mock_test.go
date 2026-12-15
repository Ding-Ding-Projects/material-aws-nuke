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

type mockEMRContainersJobTemplateClient struct {
	mock.Mock
}

func (m *mockEMRContainersJobTemplateClient) ListJobTemplates(ctx context.Context,
	params *emrcontainers.ListJobTemplatesInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.ListJobTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.ListJobTemplatesOutput), args.Error(1)
}

func (m *mockEMRContainersJobTemplateClient) DeleteJobTemplate(ctx context.Context,
	params *emrcontainers.DeleteJobTemplateInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.DeleteJobTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.DeleteJobTemplateOutput), args.Error(1)
}

func Test_EMRContainersJobTemplate_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EMRContainersJobTemplate{
		ID:        ptr.String("ecjt-id"),
		ARN:       ptr.String("ecjt-arn"),
		Name:      ptr.String("ecjt-name"),
		CreatedAt: &now,
		Tags:      map[string]string{"ecjt-tag": "ecjt-tag-value"},
	}

	props := r.Properties()

	a.Equal("ecjt-id", props.Get("ID"))
	a.Equal("ecjt-arn", props.Get("ARN"))
	a.Equal("ecjt-name", props.Get("Name"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ecjt-tag-value", props.Get("tag:ecjt-tag"))
}

func Test_EMRContainersJobTemplate_String(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersJobTemplate{
		Name: ptr.String("ecjt-name-string"),
	}

	a.Equal("ecjt-name-string", r.String())
}

func Test_Mock_EMRContainersJobTemplate_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEMRContainersJobTemplateClient)

	r := &EMRContainersJobTemplate{
		svc: mockSvc,
		ID:  ptr.String("ecjt-id-remove"),
	}

	mockSvc.On("DeleteJobTemplate", mock.Anything, &emrcontainers.DeleteJobTemplateInput{
		Id: ptr.String("ecjt-id-remove"),
	}).Return(&emrcontainers.DeleteJobTemplateOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EMRContainersJobTemplate_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ecjt-tag"
	tagValue := "ecjt-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEMRContainersJobTemplateClient)

	firstPage := mock.MatchedBy(func(in *emrcontainers.ListJobTemplatesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *emrcontainers.ListJobTemplatesInput) bool {
		return aws.ToString(in.NextToken) == "ecjt-page-2"
	})

	page1 := &emrcontainers.ListJobTemplatesOutput{
		Templates: []emrcontainerstypes.JobTemplate{
			{
				Id:        ptr.String("ecjt-id-0"),
				Arn:       ptr.String("ecjt-arn-0"),
				Name:      ptr.String("ecjt-name-0"),
				CreatedAt: &now,
				Tags:      map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("ecjt-page-2"),
	}
	mockSvc.On("ListJobTemplates", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &emrcontainers.ListJobTemplatesOutput{
		Templates: []emrcontainerstypes.JobTemplate{
			{
				Id:        ptr.String("ecjt-id-1"),
				Arn:       ptr.String("ecjt-arn-1"),
				Name:      ptr.String("ecjt-name-1"),
				CreatedAt: &now,
				Tags:      map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("ListJobTemplates", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := EMRContainersJobTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EMRContainersJobTemplate)
	a.Equal("ecjt-id-0", aws.ToString(r.ID))
	a.Equal("ecjt-arn-0", aws.ToString(r.ARN))
	a.Equal("ecjt-name-0", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EMRContainersJobTemplate)
	a.Equal("ecjt-id-1", aws.ToString(r.ID))
	a.Equal("ecjt-arn-1", aws.ToString(r.ARN))
	a.Equal("ecjt-name-1", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
