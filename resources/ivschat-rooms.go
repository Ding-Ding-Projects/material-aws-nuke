package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivschat"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSChatRoomResource = "IVSChatRoom"

// IVSChatRoomClient is the subset of the Amazon IVS Chat API used by the room lister and resource.
type IVSChatRoomClient interface {
	ListRooms(ctx context.Context, params *ivschat.ListRoomsInput,
		optFns ...func(*ivschat.Options)) (*ivschat.ListRoomsOutput, error)
	DeleteRoom(ctx context.Context, params *ivschat.DeleteRoomInput,
		optFns ...func(*ivschat.Options)) (*ivschat.DeleteRoomOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSChatRoomResource,
		Scope:    nuke.Account,
		Resource: &IVSChatRoom{},
		Lister:   &IVSChatRoomLister{},
	})
}

type IVSChatRoomLister struct {
	mockSvc IVSChatRoomClient
}

func (l *IVSChatRoomLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSChatRoomClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivschat.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivschat.NewListRoomsPaginator(svc, &ivschat.ListRoomsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.Rooms {
			resources = append(resources, &IVSChatRoom{
				svc:        svc,
				ID:         item.Id,
				ARN:        item.Arn,
				Name:       item.Name,
				CreateTime: item.CreateTime,
				Tags:       item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSChatRoom struct {
	svc        IVSChatRoomClient
	ID         *string
	ARN        *string
	Name       *string
	CreateTime *time.Time
	Tags       map[string]string
}

func (r *IVSChatRoom) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRoom(ctx, &ivschat.DeleteRoomInput{
		Identifier: r.ARN,
	})
	return err
}

func (r *IVSChatRoom) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSChatRoom) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
