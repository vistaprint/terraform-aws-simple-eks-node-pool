package test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/gruntwork-io/terratest/modules/k8s"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/stretchr/testify/require"
)

func TestTerraformBasicExample(t *testing.T) {
	t.Parallel()

	awsProfile := os.Getenv("AWS_PROFILE")
	require.NotEmpty(t, awsProfile)

	awsRegion := os.Getenv("AWS_DEFAULT_REGION")
	require.NotEmpty(t, awsRegion)

	clusterName := os.Getenv("SIMPLE_EKS_TEST_CLUSTER_NAME")
	require.NotEmpty(t, clusterName)

	skipDestroy := os.Getenv("SKIP_DESTROY") == "true"

	terraformOptions := terraform.WithDefaultRetryableErrors(t, &terraform.Options{
		TerraformDir: "../examples/basic",
		Vars: map[string]any{
			"aws_profile":  awsProfile,
			"aws_region":   awsRegion,
			"cluster_name": clusterName,
		},
		NoColor: true,
		Upgrade: true,
	})

	if !skipDestroy {
		defer terraform.Destroy(t, terraformOptions)
	}

	terraform.InitAndApply(t, terraformOptions)

	checkNodePoolExists(t, awsRegion, clusterName, "test")
}

func checkNodePoolExists(t *testing.T, region string, clusterName string, nodePoolName string) {
	contextName, err := getClusterContextName(t.Context(), region, clusterName)
	require.NoError(t, err)

	options := k8s.NewKubectlOptions(contextName, "", "default")
	_, err = k8s.RunKubectlAndGetOutputE(t, options, "get", "nodepool", nodePoolName)
	require.NoError(t, err)
}

func getClusterContextName(
	ctx context.Context,
	region string,
	clusterName string,
) (string, error) {
	accountId, err := getAwsAccountId(ctx)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("arn:aws:eks:%s:%s:cluster/%s", region, accountId, clusterName), nil
}

func getAwsAccountId(ctx context.Context) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", err
	}

	client := sts.NewFromConfig(cfg)
	output, err := client.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return "", err
	}

	return *output.Account, nil
}
