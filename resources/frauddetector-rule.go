package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/frauddetector"
	frauddetectortypes "github.com/aws/aws-sdk-go-v2/service/frauddetector/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const FraudDetectorRuleResource = "FraudDetectorRule"

// FraudDetectorRuleClient is the interface for the frauddetector operations used by the Fraud Detector rule
// version lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorRuleClient interface {
	GetDetectors(ctx context.Context, params *frauddetector.GetDetectorsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetDetectorsOutput, error)
	GetRules(ctx context.Context, params *frauddetector.GetRulesInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetRulesOutput, error)
	DeleteRule(ctx context.Context, params *frauddetector.DeleteRuleInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteRuleOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorRuleResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorRule{},
		Lister:   &FraudDetectorRuleLister{},
		DependsOn: []string{
			FraudDetectorDetectorVersionResource,
		},
	})
}

type FraudDetectorRuleLister struct {
	mockSvc FraudDetectorRuleClient
}

func (l *FraudDetectorRuleLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorRuleClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &frauddetector.GetDetectorsInput{}
	parentPaginator := frauddetector.NewGetDetectorsPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.Detectors {
			p := &parentPage.Detectors[i]
			parents = append(parents, aws.ToString(p.DetectorId))
		}
	}

	for _, parent := range parents {
		params := &frauddetector.GetRulesInput{
			DetectorId: aws.String(parent),
		}
		paginator := frauddetector.NewGetRulesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.RuleDetails {
				item := &resp.RuleDetails[i]
				resources = append(resources, &FraudDetectorRule{
					svc:         svc,
					DetectorID:  item.DetectorId,
					RuleID:      item.RuleId,
					RuleVersion: item.RuleVersion,
					ARN:         item.Arn,
					CreatedAt:   item.CreatedTime,
				})
			}
		}
	}

	return resources, nil
}

// FraudDetectorRule represents a Fraud Detector rule version.
type FraudDetectorRule struct {
	svc         FraudDetectorRuleClient
	DetectorID  *string
	RuleID      *string
	RuleVersion *string
	ARN         *string
	CreatedAt   *string
}

func (r *FraudDetectorRule) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRule(ctx, &frauddetector.DeleteRuleInput{
		Rule: &frauddetectortypes.Rule{
			DetectorId:  r.DetectorID,
			RuleId:      r.RuleID,
			RuleVersion: r.RuleVersion,
		},
	})
	return err
}

func (r *FraudDetectorRule) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorRule) String() string {
	return aws.ToString(r.DetectorID) + ":" + aws.ToString(r.RuleID) + ":" + aws.ToString(r.RuleVersion)
}
