module github.com/ekristen/aws-nuke/v3

go 1.26.1

require (
	github.com/aws/aws-sdk-go v1.55.8
	github.com/aws/aws-sdk-go-v2 v1.50.0
	github.com/aws/aws-sdk-go-v2/config v1.28.11
	github.com/aws/aws-sdk-go-v2/credentials v1.17.71
	github.com/aws/aws-sdk-go-v2/service/amp v1.36.0
	github.com/aws/aws-sdk-go-v2/service/apigateway v1.28.12
	github.com/aws/aws-sdk-go-v2/service/appsync v1.42.3
	github.com/aws/aws-sdk-go-v2/service/bedrock v1.64.0
	github.com/aws/aws-sdk-go-v2/service/bedrockagentcorecontrol v1.68.0
	github.com/aws/aws-sdk-go-v2/service/cloudfront v1.44.12
	github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs v1.65.0
	github.com/aws/aws-sdk-go-v2/service/comprehend v1.40.17
	github.com/aws/aws-sdk-go-v2/service/docdb v1.41.7
	github.com/aws/aws-sdk-go-v2/service/docdbelastic v1.15.5
	github.com/aws/aws-sdk-go-v2/service/dsql v1.1.2
	github.com/aws/aws-sdk-go-v2/service/ec2 v1.239.0
	github.com/aws/aws-sdk-go-v2/service/ecs v1.80.0
	github.com/aws/aws-sdk-go-v2/service/efs v1.35.4
	github.com/aws/aws-sdk-go-v2/service/eks v1.74.10
	github.com/aws/aws-sdk-go-v2/service/emrserverless v1.31.0
	github.com/aws/aws-sdk-go-v2/service/fis v1.44.0
	github.com/aws/aws-sdk-go-v2/service/iam v1.38.10
	github.com/aws/aws-sdk-go-v2/service/inspector2 v1.44.12
	github.com/aws/aws-sdk-go-v2/service/lakeformation v1.46.6
	github.com/aws/aws-sdk-go-v2/service/lambda v1.88.5
	github.com/aws/aws-sdk-go-v2/service/mgn v1.37.6
	github.com/aws/aws-sdk-go-v2/service/neptunegraph v1.17.6
	github.com/aws/aws-sdk-go-v2/service/networkfirewall v1.53.0
	github.com/aws/aws-sdk-go-v2/service/qbusiness v1.34.8
	github.com/aws/aws-sdk-go-v2/service/ram v1.34.19
	github.com/aws/aws-sdk-go-v2/service/route53profiles v1.4.17
	github.com/aws/aws-sdk-go-v2/service/route53resolver v1.41.5
	github.com/aws/aws-sdk-go-v2/service/s3 v1.97.3
	github.com/aws/aws-sdk-go-v2/service/s3control v1.52.7
	github.com/aws/aws-sdk-go-v2/service/s3files v1.0.3
	github.com/aws/aws-sdk-go-v2/service/s3tables v1.15.1
	github.com/aws/aws-sdk-go-v2/service/s3vectors v1.4.10
	github.com/aws/aws-sdk-go-v2/service/securityhub v1.82.0
	github.com/aws/aws-sdk-go-v2/service/shield v1.34.25
	github.com/aws/aws-sdk-go-v2/service/sqs v1.42.25
	github.com/aws/aws-sdk-go-v2/service/ssmquicksetup v1.3.10
	github.com/aws/aws-sdk-go-v2/service/sts v1.34.1
	github.com/aws/aws-sdk-go-v2/service/textract v1.40.22
	github.com/aws/aws-sdk-go-v2/service/timestreaminfluxdb v1.20.6
	github.com/aws/aws-sdk-go-v2/service/transfer v1.55.5
	github.com/aws/smithy-go v1.30.1
	github.com/ekristen/libnuke v1.3.0
	github.com/fatih/color v1.19.0
	github.com/golang/mock v1.6.0
	github.com/google/uuid v1.6.0
	github.com/gotidy/ptr v1.4.0
	github.com/iancoleman/strcase v0.3.0
	github.com/pkg/errors v0.9.1
	github.com/sirupsen/logrus v1.9.4
	github.com/stretchr/testify v1.11.1
	github.com/urfave/cli/v3 v3.10.1
	go.uber.org/mock v0.6.0
	go.uber.org/ratelimit v0.3.1
	golang.org/x/text v0.34.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.10 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.16.33 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.17 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.17 // indirect
	github.com/aws/aws-sdk-go-v2/internal/ini v1.8.1 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.4.22 // indirect
	github.com/aws/aws-sdk-go-v2/service/appflow v1.63.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/auditmanager v1.57.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/b2bi v1.0.0-preview.148 // indirect
	github.com/aws/aws-sdk-go-v2/service/backupgateway v1.38.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/braket v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chatbot v1.26.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chimesdkidentity v1.38.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines v1.37.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chimesdkmessaging v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/chimesdkvoice v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/cleanrooms v1.63.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codeconnections v1.24.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/codegurusecurity v1.28.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/connect v1.223.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/customerprofiles v1.79.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/dataexchange v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/datasync v1.72.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/datazone v1.87.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/deadline v1.47.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/detective v1.49.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/devopsguru v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/directconnect v1.58.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/dlm v1.48.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/drs v1.54.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/emrcontainers v1.56.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/entityresolution v1.40.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/finspace v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/forecast v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/frauddetector v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/glacier v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/greengrass v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/greengrassv2 v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/groundstation v1.54.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/healthlake v1.56.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.7 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.9.13 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery v1.13.17 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.13.21 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.19.21 // indirect
	github.com/aws/aws-sdk-go-v2/service/internetmonitor v1.37.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/iotanalytics v1.32.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/iotevents v1.35.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/iotfleetwise v1.42.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/iotwireless v1.69.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ivs v1.65.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ivschat v1.33.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ivsrealtime v1.47.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/kafkaconnect v1.44.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/keyspaces v1.39.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lexmodelsv2 v1.74.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/licensemanager v1.50.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/location v1.62.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lookoutequipment v1.51.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/lookoutmetrics v1.37.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/lookoutvision v1.33.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/m2 v1.37.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mailmanager v1.29.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediaconnect v1.66.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediapackagev2 v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mediapackagevod v1.50.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/medicalimaging v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/mwaa v1.52.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/networkmonitor v1.24.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/oam v1.34.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/omics v1.63.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/outposts v1.76.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/panorama v1.29.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/paymentcryptography v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pcaconnectorad v1.27.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/pcaconnectorscep v1.22.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/personalize v1.58.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/proton v1.50.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/rbin v1.38.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/resiliencehub v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness v1.37.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/s3outposts v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/schemas v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/securitylake v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssmcontacts v1.43.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssmincidents v1.50.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.25.6 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.30.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/supplychain v1.28.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/swf v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/synthetics v1.55.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/timestreamwrite v1.47.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/translate v1.45.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/verifiedpermissions v1.46.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/voiceid v1.41.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/vpclattice v1.36.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/wellarchitected v1.53.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/workmail v1.47.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/workspacesthinclient v1.31.0 // indirect
	github.com/aws/aws-sdk-go-v2/service/workspacesweb v1.50.0 // indirect
	github.com/benbjohnson/clock v1.3.0 // indirect
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/jmespath/go-jmespath v0.4.0 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/mattn/go-colorable v0.1.14 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mb0/glob v0.0.0-20160210091149-1eb79d2de6c4 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	github.com/rogpeppe/go-internal v1.11.0 // indirect
	github.com/stevenle/topsort v0.2.0 // indirect
	github.com/stretchr/objx v0.5.2 // indirect
	golang.org/x/sync v0.19.0 // indirect
	golang.org/x/sys v0.42.0 // indirect
	gopkg.in/check.v1 v1.0.0-20201130134442-10cb98267c6c // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
)
