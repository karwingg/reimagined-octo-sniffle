package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	kms "github.com/alibabacloud-go/kms-20160120/client"
	rpc "github.com/alibabacloud-go/tea-rpc/client"
	credential "github.com/aliyun/credentials-go/credentials"
	"github.com/google/uuid"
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
	Batch         string
}

type SecretValue map[string]interface{}

type SecretManager interface {
	GetSecretValue(appConfig AppConfig) (SecretValue, string, error)
	PutSecretValue(appConfig AppConfig, secretValue SecretValue, secretVersionId string) error
}

type KMSSecretManager struct {
	client *kms.Client
}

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

	// stsClient, err := createSTSClient(appConfig.Region)
	// if err != nil {
	// 	slog.Error("Failed to create Container Registry client", "error", err)
	// 	os.Exit(1)
	// }

	// _, err = stsClient.GetCallerIdentity()
	// if err != nil {
	// 	slog.Error("Failed to get caller identity in STS", "error", err)
	// 	os.Exit(1)
	// }

	sm := &KMSSecretManager{client: kmsClient}

	switch appConfig.Mode {
	case "select":
		// if appConfig.Mode == "select" {
		// 	slog.Error("Select mode is prohibited on this version of program")
		// 	os.Exit(1)
		// }
		kmsSecretValue, kmsSecretVersionId, err := sm.GetSecretValue(appConfig)
		if err != nil {
			slog.Error("Failed to get secret value from KMS secret", "error", err)
			os.Exit(1)
		}
		//
		result := fmt.Sprintf("Current Secret Value: %v\nCurrent Secret Version: %v", kmsSecretValue, kmsSecretVersionId)
		gha.AddMask(result)
		fmt.Println(result)

	case "insert":
		kmsSecretValue, kmsSecretVersionId, err := sm.GetSecretValue(appConfig)
		if err != nil {
			slog.Error("Failed to get secret value from KMS secret", "error", err)
			os.Exit(1)
		}

		if keyExistsInMap(kmsSecretValue, appConfig.Key) {
			slog.Error("Key already exists in the secret", "key", appConfig.Key)
			os.Exit(1)
		}
		slog.Info("Key does not exist in secret map")

		kmsSecretValue[appConfig.Key] = appConfig.Value
		slog.Info("Incrementing Version ID", "versionId", kmsSecretVersionId)
		kmsSecretVersionId = incrementVersionId(kmsSecretVersionId)

		err = sm.PutSecretValue(appConfig, kmsSecretValue, kmsSecretVersionId)
		if err != nil {
			slog.Error("Failed to put secret value", "error", err)
			os.Exit(1)
		}
		slog.Info("Successfully updated secret in KMS")

	case "update":
		kmsSecretValue, kmsSecretVersionId, err := sm.GetSecretValue(appConfig)
		if err != nil {
			slog.Error("Failed to get secret value from KMS secret", "error", err)
			os.Exit(1)
		}

		if !keyExistsInMap(kmsSecretValue, appConfig.Key) {
			slog.Error("Key does not exist in the secret", "key", appConfig.Key)
			os.Exit(1)
		}
		slog.Info("Key exists in secret map")

		kmsSecretValue[appConfig.Key] = appConfig.Value
		slog.Info("Incrementing Version ID", "versionId", kmsSecretVersionId)
		kmsSecretVersionId = incrementVersionId(kmsSecretVersionId)

		err = sm.PutSecretValue(appConfig, kmsSecretValue, kmsSecretVersionId)
		if err != nil {
			slog.Error("Failed to put secret value", "error", err)
			os.Exit(1)
		}
		slog.Info("Successfully updated secret in KMS")

	case "delete":
		kmsSecretValue, kmsSecretVersionId, err := sm.GetSecretValue(appConfig)
		if err != nil {
			slog.Error("Failed to get secret value from KMS secret", "error", err)
			os.Exit(1)
		}

		if !keyExistsInMap(kmsSecretValue, appConfig.Key) {
			slog.Error("Key does not exist in the secret", "key", appConfig.Key)
			os.Exit(1)
		}
		slog.Info("Key exists in secret map")

		delete(kmsSecretValue, appConfig.Key)
		slog.Info("Key removed from secret map", "key", appConfig.Key)

		slog.Info("Incrementing Version ID", "versionId", kmsSecretVersionId)
		kmsSecretVersionId = incrementVersionId(kmsSecretVersionId)

		err = sm.PutSecretValue(appConfig, kmsSecretValue, kmsSecretVersionId)
		if err != nil {
			slog.Error("Failed to put secret value", "error", err)
			os.Exit(1)
		}
		slog.Info("Successfully updated secret in KMS")

	case "batch":
		_, kmsSecretVersionId, err := sm.GetSecretValue(appConfig)
		if err != nil {
			slog.Error("Failed to get secret value from KMS secret", "error", err)
			os.Exit(1)
		}

		slog.Info("Incrementing Version ID", "versionId", kmsSecretVersionId)
		kmsSecretVersionId = incrementVersionId(kmsSecretVersionId)

		var kmsSecretValue SecretValue
		err = json.Unmarshal([]byte(appConfig.Batch), &kmsSecretValue)
		if err != nil {
			slog.Error("Failed to parse batch input", "error", err)
			os.Exit(1)
		}

		err = sm.PutSecretValue(appConfig, kmsSecretValue, kmsSecretVersionId)
		if err != nil {
			slog.Error("Failed to put batch secret value", "error", err)
			os.Exit(1)
		}
		slog.Info("Successfully updated batch secret in KMS")

	default:
		slog.Error("Invalid mode. Must be either 'insert' or 'update' or 'select'", "mode", appConfig.Mode)
		os.Exit(1)
	}
}

// func createClient[T any](region string, createFn func(*openapi.Config) (*T, error)) (*T, error) {
// 	slog.Info("Creating client", "region", region)

// 	cred, err := credentials.NewCredential(nil)
// 	if err != nil {
// 		return nil, err
// 	}

// 	client, err := createFn(&openapi.Config{
// 		RegionId:   &region,
// 		Credential: cred,
// 	})
// 	if err != nil {
// 		return nil, err
// 	}

// 	slog.Info("Client created successfully")
// 	return client, nil
// }

// func createSTSClient(region string) (*sts.Client, error) {
// 	return createClient(region, func(config *openapi.Config) (*sts.Client, error) {
// 		return sts.NewClient(config)
// 	})
// }

func createKMSClient(region string) (*kms.Client, error) {
	slog.Info("Creating KMS client", "region", region)

	config := new(rpc.Config)
	config.SetRegionId(region)

	cred, err := credential.NewCredential(nil)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("kms.%v.aliyuncs.com", region)

	config.SetCredential(cred).
		SetEndpoint(endpoint)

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
	appConfig.Batch = gha.GetInput("batch")

	// gha.AddMask(appConfig.Key)
	gha.AddMask(appConfig.Value)
	gha.AddMask(appConfig.Batch)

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

	slog.Debug("Application configuration set successfully")
	return appConfig, nil
}

func (sm *KMSSecretManager) GetSecretValue(appConfig AppConfig) (SecretValue, string, error) {
	var secretData SecretValue

	getSecretValueRequest := kms.GetSecretValueRequest{
		SecretName:   &appConfig.SecretStore,
		VersionStage: &appConfig.SecretVersion,
	}

	secretValueResponse, err := sm.client.GetSecretValue(&getSecretValueRequest)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch secret value for %s: %w", appConfig.SecretStore, err)
	}

	if secretValueResponse.SecretData == nil || len(*secretValueResponse.SecretData) == 0 || *secretValueResponse.SecretData == "Secret data" {
		slog.Info("Secret data is empty, initializing an empty secret map")
		secretData = make(SecretValue)
	} else {
		if err := json.Unmarshal([]byte(*secretValueResponse.SecretData), &secretData); err != nil {
			return nil, "", fmt.Errorf("failed to parse secret value for %s: %w", appConfig.SecretStore, err)
		}
	}

	secretVersionId := *secretValueResponse.VersionId
	return secretData, secretVersionId, nil
}

func (sm *KMSSecretManager) PutSecretValue(appConfig AppConfig, secretValue SecretValue, secretVersionId string) error {
	slog.Info("Putting updated secret value", "secretStore", appConfig.SecretStore)

	secretDataBytes, err := json.Marshal(secretValue)
	if err != nil {
		return fmt.Errorf("failed to marshal updated secret data: %w", err)
	}

	putSecretValueRequest := kms.PutSecretValueRequest{
		SecretName: &appConfig.SecretStore,
		SecretData: stringPtr(string(secretDataBytes)),
		VersionId:  &secretVersionId,
	}

	_, err = sm.client.PutSecretValue(&putSecretValueRequest)
	if err != nil {
		return fmt.Errorf("failed to put secret value for %s: %w", appConfig.SecretStore, err)
	}

	slog.Info("PutSecretValue request succeeded")
	return nil
}

func keyExistsInMap(secretMap SecretValue, key string) bool {
	slog.Debug("Checking against the secretValueMapKey with input: ", "inputMapKey", key)
	_, exists := secretMap[key]
	return exists
}

func incrementVersionId(versionId string) string {
	slog.Debug("Incrementing against versionID found in secretVersionId", "versionId", versionId)
	if strings.HasPrefix(versionId, "v") {
		numberStr := strings.TrimPrefix(versionId, "v")
		if number, err := strconv.Atoi(numberStr); err == nil {
			if number >= 1 {
				return fmt.Sprintf("v%d", number+1)
			}
		}
	}
	return uuid.NewString()
}

func stringPtr(s string) *string {
	return &s
}
