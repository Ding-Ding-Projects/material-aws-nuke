package resources

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/devopsguru"
	devopsgurutypes "github.com/aws/aws-sdk-go-v2/service/devopsguru/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DevOpsGuruResourceCollectionResource = "DevOpsGuruResourceCollection"

// DevOpsGuruResourceCollectionClient is the subset of the DevOps Guru API used by the resource
// collection lister and resource, so both can be exercised with a mock.
type DevOpsGuruResourceCollectionClient interface {
	GetResourceCollection(ctx context.Context, params *devopsguru.GetResourceCollectionInput,
		optFns ...func(*devopsguru.Options)) (*devopsguru.GetResourceCollectionOutput, error)
	UpdateResourceCollection(ctx context.Context, params *devopsguru.UpdateResourceCollectionInput,
		optFns ...func(*devopsguru.Options)) (*devopsguru.UpdateResourceCollectionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DevOpsGuruResourceCollectionResource,
		Scope:    nuke.Account,
		Resource: &DevOpsGuruResourceCollection{},
		Lister:   &DevOpsGuruResourceCollectionLister{},
	})
}

// DevOpsGuruResourceCollectionLister lists the entries that define what DevOps Guru analyzes, which
// is what DevOps Guru bills for. Each CloudFormation stack name (a single "*" entry means every stack
// in the account) and each tag key is one resource. Removing an entry takes it out of the collection;
// the stacks and tagged resources themselves are not touched.
type DevOpsGuruResourceCollectionLister struct {
	mockSvc DevOpsGuruResourceCollectionClient
}

func (l *DevOpsGuruResourceCollectionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DevOpsGuruResourceCollectionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = devopsguru.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	stacks := devopsguru.NewGetResourceCollectionPaginator(svc, &devopsguru.GetResourceCollectionInput{
		ResourceCollectionType: devopsgurutypes.ResourceCollectionTypeAwsCloudFormation,
	})

	for stacks.HasMorePages() {
		resp, err := stacks.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		if resp.ResourceCollection == nil || resp.ResourceCollection.CloudFormation == nil {
			continue
		}

		for _, stackName := range resp.ResourceCollection.CloudFormation.StackNames {
			resources = append(resources, &DevOpsGuruResourceCollection{
				svc:       svc,
				Type:      string(devopsgurutypes.ResourceCollectionTypeAwsCloudFormation),
				StackName: aws.String(stackName),
			})
		}
	}

	// Tag values for one key can be spread over several pages, so they are merged per key.
	tagValues := map[string][]string{}
	var tagKeys []string

	tags := devopsguru.NewGetResourceCollectionPaginator(svc, &devopsguru.GetResourceCollectionInput{
		ResourceCollectionType: devopsgurutypes.ResourceCollectionTypeAwsTags,
	})

	for tags.HasMorePages() {
		resp, err := tags.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		if resp.ResourceCollection == nil {
			continue
		}

		for _, tag := range resp.ResourceCollection.Tags {
			if tag.AppBoundaryKey == nil {
				continue
			}
			key := *tag.AppBoundaryKey
			if _, seen := tagValues[key]; !seen {
				tagKeys = append(tagKeys, key)
			}
			tagValues[key] = append(tagValues[key], tag.TagValues...)
		}
	}

	for _, key := range tagKeys {
		resources = append(resources, &DevOpsGuruResourceCollection{
			svc:            svc,
			Type:           string(devopsgurutypes.ResourceCollectionTypeAwsTags),
			AppBoundaryKey: aws.String(key),
			TagValues:      strings.Join(tagValues[key], ","),
			tagValues:      tagValues[key],
		})
	}

	return resources, nil
}

type DevOpsGuruResourceCollection struct {
	svc            DevOpsGuruResourceCollectionClient
	Type           string
	StackName      *string
	AppBoundaryKey *string
	TagValues      string
	tagValues      []string
}

func (r *DevOpsGuruResourceCollection) Remove(ctx context.Context) error {
	filter := &devopsgurutypes.UpdateResourceCollectionFilter{}

	if r.Type == string(devopsgurutypes.ResourceCollectionTypeAwsTags) {
		filter.Tags = []devopsgurutypes.UpdateTagCollectionFilter{
			{
				AppBoundaryKey: r.AppBoundaryKey,
				TagValues:      r.tagValues,
			},
		}
	} else {
		filter.CloudFormation = &devopsgurutypes.UpdateCloudFormationCollectionFilter{
			StackNames: []string{*r.StackName},
		}
	}

	_, err := r.svc.UpdateResourceCollection(ctx, &devopsguru.UpdateResourceCollectionInput{
		Action:             devopsgurutypes.UpdateResourceCollectionActionRemove,
		ResourceCollection: filter,
	})
	return err
}

func (r *DevOpsGuruResourceCollection) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DevOpsGuruResourceCollection) String() string {
	if r.Type == string(devopsgurutypes.ResourceCollectionTypeAwsTags) {
		return r.Type + ":" + *r.AppBoundaryKey
	}
	return r.Type + ":" + *r.StackName
}
