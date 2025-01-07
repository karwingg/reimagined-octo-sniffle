package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	kms "github.com/alibabacloud-go/kms-20160120/client"
	sts "github.com/alibabacloud-go/sts-20150401/client"
	rpc "github.com/alibabacloud-go/tea-rpc/client"
	"github.com/aliyun/credentials-go/credentials"
	credential "github.com/aliyun/credentials-go/credentials"
	gha "github.com/sethvargo/go-githubactions"
)

type AppConfig struct {
	Environment   string
	Region        string
	Mode          string
	SecretStore   string
	SecretType    string
	SecretVersion string
	Key           string
	Value         string
}

type SecretValue map[string]interface{}

func main() {
	slog.Info("Starting main function")

	appConfig, err := setupAppConfig()
	if err != nil {
		slog.Error("Failed to set up AppConfig", "error", err)
		os.Exit(1)
	}

	kmsClient, err := createKMSClient(appConfig.Region)
	if err != nil {
		slog.Error("Failed to create KMS client", "error", err)
		os.Exit(1)
	}

	stsClient, err := createSTSClient(appConfig.Region)
	if err != nil {
		slog.Error("Failed to create Container Registry client", "error", err)
		os.Exit(1)
	}

	stsGetCallerIdentityResponse, err := stsClient.GetCallerIdentity()
	if err != nil {
		slog.Error("Failed to get caller identity in STS", "error", err)
		os.Exit(1)
	}

	fmt.Println(stsGetCallerIdentityResponse)

	kmsSecretValue, err := getSecretValue(kmsClient, appConfig)
	if err != nil {
		slog.Error("Failed to get secret value from KMS secret", "error", err)
	}
	fmt.Println(kmsSecretValue)

}

func createClient[T any](region string, createFn func(*openapi.Config) (*T, error)) (*T, error) {
	slog.Info("Creating client", "region", region)

	cred, err := credentials.NewCredential(nil)
	if err != nil {
		return nil, err
	}

	client, err := createFn(&openapi.Config{
		RegionId:   &region,
		Credential: cred,
	})
	if err != nil {
		return nil, err
	}

	slog.Info("Client created successfully")
	return client, nil
}

func createSTSClient(region string) (*sts.Client, error) {
	return createClient(region, func(config *openapi.Config) (*sts.Client, error) {
		return sts.NewClient(config)
	})
}

func createKMSClient(region string) (*kms.Client, error) {
	slog.Info("Creating KMS client", "region", region)

	config := new(rpc.Config)
	config.SetRegionId(region)

	cred, err := credential.NewCredential(nil)
	if err != nil {
		return nil, err
	}

	config.SetCredential(cred).
		SetEndpoint("kms.ap-southeast-3.aliyuncs.com")

	client, err := kms.NewClient(config)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func setupAppConfig() (AppConfig, error) {
	slog.Info("Setting up application configuration from GitHub Actions inputs")

	var appConfig AppConfig

	appConfig.Environment = gha.GetInput("environment")
	appConfig.Region = gha.GetInput("region")
	appConfig.Mode = gha.GetInput("mode")
	appConfig.SecretStore = gha.GetInput("secret_store")
	appConfig.SecretType = gha.GetInput("secret_type")
	appConfig.SecretVersion = gha.GetInput("secret_version")
	appConfig.Key = gha.GetInput("key")
	appConfig.Value = gha.GetInput("value")

	if appConfig.Environment == "" {
		slog.Error("Missing required composite actions input: environment")
		os.Exit(1)
	}
	if appConfig.Region == "" {
		slog.Error("Missing required composite actions input: region")
		os.Exit(1)
	}
	if appConfig.Mode == "" {
		slog.Error("Missing required composite actions input: mode")
		os.Exit(1)
	}
	if appConfig.SecretStore == "" {
		slog.Error("Missing required composite actions input: secret_store")
		os.Exit(1)
	}
	if appConfig.SecretType == "" {
		slog.Error("Missing required composite actions input: secret_type")
		os.Exit(1)
	}
	if appConfig.SecretVersion == "" {
		slog.Error("Missing required composite actions input: secret_version")
		os.Exit(1)
	}
	if appConfig.Key == "" {
		slog.Error("Missing required composite actions input: key")
		os.Exit(1)
	}
	if appConfig.Value == "" {
		slog.Error("Missing required composite actions input: value")
		os.Exit(1)
	}

	slog.Info("Application configuration set successfully", "config", appConfig)
	return appConfig, nil
}

func getSecretValue(client *kms.Client, appConfig AppConfig) (SecretValue, error) {
	var secretData SecretValue

	getSecretValueRequest := kms.GetSecretValueRequest{
		SecretName:   &appConfig.SecretStore,
		VersionStage: &appConfig.SecretVersion,
	}

	secretValueResponse, err := client.GetSecretValue(&getSecretValueRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch secret value for %s: %w", appConfig.SecretStore, err)
	}

	if err := json.Unmarshal([]byte(*secretValueResponse.SecretData), &secretData); err != nil {
		return nil, fmt.Errorf("failed to parse secret value for %s: %w", appConfig.SecretStore, err)
	}

	return secretData, nil
}

// func parseContainerRepoURL(registryURL, repoNamespace, repoName string, client *cr.Client) (*ContainerRepo, error) {
// 	// repoParts := strings.SplitN(registryURL, "/", 2)
// 	// if len(repoParts) != 2 {
// 	// 	gha.Fatalf("Invalid repo URL format")
// 	// }

// 	// repoRegistry := repoParts[0]
// 	// repoPath := repoParts[1]

// 	slog.Info("Parsing container repo URL", "registryURL", registryURL, "namespace", repoNamespace, "repoName", repoName)

// 	// Example: <registry>-registry-vpc.<region>.cr.aliyuncs.com/<namespace>/<repo>
// 	registryParts := strings.Split(registryURL, ".")
// 	if len(registryParts) < 2 {
// 		slog.Error("Invalid host URL format", "registryURL", registryURL)
// 	}

// 	registryFullname := registryParts[0]
// 	const suffix = "-registry-vpc"
// 	if !strings.HasSuffix(registryFullname, suffix) {
// 		slog.Error("Host does not contain the expected suffix", "host", registryFullname, "suffix", suffix)
// 	}

// 	registryName := strings.TrimSuffix(registryFullname, suffix)
// 	registryRegion := registryParts[1]

// 	// pathParts := strings.SplitN(repoPath, "/", 2)
// 	// if len(pathParts) != 2 {
// 	// 	return nil, fmt.Errorf("invalid path format, expected '/namespace/repo'")
// 	// }
// 	// pathNamespace := pathParts[0]
// 	// pathRepoName := pathParts[1]
// 	// registryInstance := ""

// 	registryInstance, err := getInstanceId(client, registryName)
// 	if err != nil {
// 		slog.Error("Failed to get instance ID", "registryName", registryName, "error", err)
// 		return nil, err
// 	}

// 	containerRepo := &ContainerRepo{
// 		RegistryName: registryName,
// 		InstanceId:   registryInstance,
// 		Region:       registryRegion,
// 		Namespace:    repoNamespace,
// 		RepoName:     repoName,
// 	}
// 	slog.Info("Parsed container repo URL successfully", "containerRepo", containerRepo)

// 	return containerRepo, nil
// }

// func getInstanceId(client *cr.Client, registryName string) (string, error) {
// 	slog.Info("Getting instance ID", "registryName", registryName)

// 	requestInstanceStatus := "RUNNING"
// 	// var requestPageNo int32 = 1
// 	// var requestPageSize int32 = 10
// 	// requestResourceGroupId := "rg-acfnsinrx5zmgsi"

// 	listInstanceRequest := cr.ListInstanceRequest{
// 		InstanceName:   &registryName,
// 		InstanceStatus: &requestInstanceStatus,
// 	}

// 	listInstanceResult, err := client.ListInstance(&listInstanceRequest)
// 	if err != nil {
// 		slog.Error("Failed to list instances", "error", err)
// 		return "", err
// 	}

// 	fmt.Println(listInstanceResult)

// 	if len(listInstanceResult.Body.Instances) == 0 {
// 		slog.Error("No instances found matching the criteria", "registryName", registryName)
// 		return "", fmt.Errorf("No instances found matching the criteria: %s", registryName)
// 	}

// 	registryInstance := listInstanceResult.Body.Instances[0].InstanceId
// 	slog.Info("Instance ID retrieved successfully", "instanceId", *registryInstance)
// 	return *registryInstance, nil
// }
