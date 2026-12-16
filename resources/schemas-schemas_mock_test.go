package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/schemas"
	schemastypes "github.com/aws/aws-sdk-go-v2/service/schemas/types"
)

func Test_Mock_SchemasSchema_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSchemasClient)
	expectSchemasRegistries(mockSvc)

	mockSvc.On("ListSchemas", mock.Anything, mock.MatchedBy(func(in *schemas.ListSchemasInput) bool {
		return *in.RegistryName == "custom" && in.NextToken == nil
	})).Return(&schemas.ListSchemasOutput{
		Schemas:   []schemastypes.SchemaSummary{{SchemaName: ptr.String("order.created")}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListSchemas", mock.Anything, mock.MatchedBy(func(in *schemas.ListSchemasInput) bool {
		return *in.RegistryName == "custom" && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&schemas.ListSchemasOutput{
		Schemas: []schemastypes.SchemaSummary{{SchemaName: ptr.String("order.shipped"), VersionCount: ptr.Int64(2)}},
	}, nil).Once()
	mockSvc.On("ListSchemas", mock.Anything, mock.MatchedBy(func(in *schemas.ListSchemasInput) bool {
		return *in.RegistryName == "discovered-schemas"
	})).Return(&schemas.ListSchemasOutput{
		Schemas: []schemastypes.SchemaSummary{{SchemaName: ptr.String("aws.ec2@StateChange")}},
	}, nil).Once()

	lister := SchemasSchemaLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.Equal("custom -> order.created", resources[0].(*SchemasSchema).String())
	a.Equal(int64(2), *resources[1].(*SchemasSchema).VersionCount)
	a.Equal("discovered-schemas", *resources[2].(*SchemasSchema).RegistryName)
	mockSvc.AssertNotCalled(t, "ListSchemas", mock.Anything, mock.MatchedBy(func(in *schemas.ListSchemasInput) bool {
		return *in.RegistryName == "aws.events"
	}))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SchemasSchema_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSchemasClient)

	mockSvc.On("DeleteSchema", mock.Anything, &schemas.DeleteSchemaInput{
		RegistryName: ptr.String("custom"),
		SchemaName:   ptr.String("order.created"),
	}).Return(&schemas.DeleteSchemaOutput{}, nil).Once()

	r := SchemasSchema{svc: mockSvc, RegistryName: ptr.String("custom"), Name: ptr.String("order.created")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_SchemasSchema_Properties(t *testing.T) {
	a := assert.New(t)

	r := SchemasSchema{
		Name:         ptr.String("order.created"),
		RegistryName: ptr.String("custom"),
		VersionCount: ptr.Int64(3),
		Tags:         map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("order.created", props.Get("Name"))
	a.Equal("custom", props.Get("RegistryName"))
	a.Equal("3", props.Get("VersionCount"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("custom -> order.created", r.String())
}
