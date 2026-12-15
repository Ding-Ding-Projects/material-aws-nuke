package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/iotfleetwise"
	iotfleetwisetypes "github.com/aws/aws-sdk-go-v2/service/iotfleetwise/types"
)

type mockIoTFleetWiseStateTemplateClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseStateTemplateClient) ListStateTemplates(
	ctx context.Context, params *iotfleetwise.ListStateTemplatesInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListStateTemplatesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListStateTemplatesOutput), args.Error(1)
}

func (m *mockIoTFleetWiseStateTemplateClient) DeleteStateTemplate(
	ctx context.Context, params *iotfleetwise.DeleteStateTemplateInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteStateTemplateOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteStateTemplateOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseStateTemplate_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseStateTemplateClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListStateTemplatesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListStateTemplatesInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseStateTemplate-page-2"
	})

	page1 := &iotfleetwise.ListStateTemplatesOutput{
		Summaries: []iotfleetwisetypes.StateTemplateSummary{{
			Id:               ptr.String("test-id"),
			Name:             ptr.String("test-name"),
			Arn:              ptr.String("test-arn"),
			SignalCatalogArn: ptr.String("test-signal-catalog-arn"),
			CreationTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseStateTemplate-page-2"),
	}
	page2 := &iotfleetwise.ListStateTemplatesOutput{
		Summaries: []iotfleetwisetypes.StateTemplateSummary{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListStateTemplates", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListStateTemplates", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseStateTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseStateTemplate)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-signal-catalog-arn", *first.SignalCatalogARN)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseStateTemplate)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseStateTemplate_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseStateTemplateClient)
	resource := IoTFleetWiseStateTemplate{
		svc:              mockSvc,
		ID:               ptr.String("test-id"),
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		CreatedAt:        ptr.Time(now),
	}

	mockSvc.On("DeleteStateTemplate", mock.Anything, &iotfleetwise.DeleteStateTemplateInput{
		Identifier: resource.ID,
	}).Return(&iotfleetwise.DeleteStateTemplateOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseStateTemplate_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseStateTemplate{
		ID:               ptr.String("test-id"),
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		CreatedAt:        ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-signal-catalog-arn", props.Get("SignalCatalogARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
