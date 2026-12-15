package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ssmincidents"
	ssmincidentstypes "github.com/aws/aws-sdk-go-v2/service/ssmincidents/types"

	libsettings "github.com/ekristen/libnuke/pkg/settings"
)

const testSSMIncidentsReplicationSetARN = "arn:aws:ssm-incidents::012345678901:replication-set/abc"

func Test_Mock_SSMIncidentsReplicationSet_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMIncidentsClient)

	mockSvc.On("ListReplicationSets", mock.Anything,
		mock.MatchedBy(func(in *ssmincidents.ListReplicationSetsInput) bool { return in.NextToken == nil })).
		Return(&ssmincidents.ListReplicationSetsOutput{
			ReplicationSetArns: []string{testSSMIncidentsReplicationSetARN},
			NextToken:          ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListReplicationSets", mock.Anything,
		mock.MatchedBy(func(in *ssmincidents.ListReplicationSetsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&ssmincidents.ListReplicationSetsOutput{}, nil).Once()
	mockSvc.On("GetReplicationSet", mock.Anything, &ssmincidents.GetReplicationSetInput{
		Arn: ptr.String(testSSMIncidentsReplicationSetARN),
	}).Return(&ssmincidents.GetReplicationSetOutput{
		ReplicationSet: &ssmincidentstypes.ReplicationSet{
			Arn:               ptr.String(testSSMIncidentsReplicationSetARN),
			Status:            ssmincidentstypes.ReplicationSetStatusActive,
			DeletionProtected: ptr.Bool(true),
			RegionMap: map[string]ssmincidentstypes.RegionInfo{
				"us-east-2": {}, "us-west-2": {},
			},
		},
	}, nil)

	lister := SSMIncidentsReplicationSetLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 1)

	set := resources[0].(*SSMIncidentsReplicationSet)
	a.Equal(testSSMIncidentsReplicationSetARN, set.String())
	a.Equal(2, *set.RegionCount)
	a.True(*set.DeletionProtected)
	a.Nil(set.Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMIncidentsReplicationSet_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMIncidentsClient)

	mockSvc.On("DeleteReplicationSet", mock.Anything, &ssmincidents.DeleteReplicationSetInput{
		Arn: ptr.String(testSSMIncidentsReplicationSetARN),
	}).Return(&ssmincidents.DeleteReplicationSetOutput{}, nil)

	// Protection is on but the setting is not enabled, so protection is left alone.
	r := SSMIncidentsReplicationSet{svc: mockSvc, ARN: ptr.String(testSSMIncidentsReplicationSetARN),
		DeletionProtected: ptr.Bool(true)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "UpdateDeletionProtection", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMIncidentsReplicationSet_Remove_DisableDeletionProtection(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSSMIncidentsClient)

	mockSvc.On("UpdateDeletionProtection", mock.Anything, &ssmincidents.UpdateDeletionProtectionInput{
		Arn:               ptr.String(testSSMIncidentsReplicationSetARN),
		DeletionProtected: ptr.Bool(false),
	}).Return(&ssmincidents.UpdateDeletionProtectionOutput{}, nil).Once()
	mockSvc.On("DeleteReplicationSet", mock.Anything, &ssmincidents.DeleteReplicationSetInput{
		Arn: ptr.String(testSSMIncidentsReplicationSetARN),
	}).Return(&ssmincidents.DeleteReplicationSetOutput{}, nil).Once()

	r := SSMIncidentsReplicationSet{svc: mockSvc, ARN: ptr.String(testSSMIncidentsReplicationSetARN),
		DeletionProtected: ptr.Bool(true)}
	r.Settings(&libsettings.Setting{"DisableDeletionProtection": true})
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SSMIncidentsReplicationSet_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := SSMIncidentsReplicationSet{
		ARN:               ptr.String(testSSMIncidentsReplicationSetARN),
		Status:            "ACTIVE",
		DeletionProtected: ptr.Bool(true),
		RegionCount:       ptr.Int(2),
		CreatedBy:         ptr.String("arn:aws:iam::012345678901:user/admin"),
		CreatedTime:       &now,
	}

	props := r.Properties()
	a.Equal(testSSMIncidentsReplicationSetARN, props.Get("ARN"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("true", props.Get("DeletionProtected"))
	a.Equal("2", props.Get("RegionCount"))
	a.Equal("arn:aws:iam::012345678901:user/admin", props.Get("CreatedBy"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedTime"))
	a.Equal(testSSMIncidentsReplicationSetARN, r.String())
}

func Test_Mock_SSMIncidentsReplicationSet_Filter(t *testing.T) {
	a := assert.New(t)

	a.Nil((&SSMIncidentsReplicationSet{Status: "ACTIVE"}).Filter())
	a.NotNil((&SSMIncidentsReplicationSet{Status: "DELETING"}).Filter())
}
