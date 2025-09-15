# Simple EKS Node Pool Module

## Node Pool Configuration

TODO

## Development

### Testing

We use [Terratest](https://github.com/gruntwork-io/terratest) to run integration tests.

Before running the tests the following environment variables must be set:

- AWS_PROFILE: the AWS profile to use for the test
- AWS_DEFAULT_REGION: region where the test cluster will be created
- SIMPLE_EKS_TEST_CLUSTER_NAME: the cluster name for which to create the node pool

Then, go into `test` folder and run:

```shell
go test -v -timeout 30m
```

## References

- https://docs.aws.amazon.com/eks/latest/userguide/create-node-pool.html
- https://karpenter.sh/docs/
- https://karpenter.sh/docs/reference/instance-types/
