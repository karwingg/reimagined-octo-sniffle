package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type FakeSecretManager struct {
	mockStore      SecretValue
	mockVersionID  string
	failOnGet      bool
	failOnPut      bool
	returnedGetErr error
	returnedPutErr error
}

func (m *FakeSecretManager) GetSecretValue(appConfig AppConfig) (SecretValue, string, error) {
	if m.failOnGet {
		return nil, "", m.returnedGetErr
	}
	return m.mockStore, m.mockVersionID, nil
}

func (m *FakeSecretManager) PutSecretValue(appConfig AppConfig, secretValue SecretValue, secretVersionId string) error {
	if m.failOnPut {
		return m.returnedPutErr
	}
	m.mockStore = secretValue
	m.mockVersionID = secretVersionId
	return nil
}

func (m *FakeSecretManager) setMockData(store SecretValue, versionId string) {
	m.mockStore = store
	m.mockVersionID = versionId
	m.failOnGet = false
	m.failOnPut = false
	m.returnedGetErr = nil
	m.returnedPutErr = nil
}

func TestSelectReturnKeyValue(t *testing.T) {
	// Arrange
	mockSM := &FakeSecretManager{}
	mockSM.setMockData(
		SecretValue{"myKey": "myValue"},
		"v1",
	)

	appConfig := AppConfig{
		Key:         "myKey",
		SecretStore: "mockSecretStore",
	}

	// Act
	secretValue, versionId, err := mockSM.GetSecretValue(appConfig)
	if err != nil {
		t.Fatalf("unexpected error getting secret value: %v", err)
	}

	// Assert
	assert := assert.New(t)
	val, ok := secretValue[appConfig.Key]
	if !ok {
		t.Fatalf("expected key %q to exist in secretValue map, but it did not", appConfig.Key)
	}
	assert.Equal(val, "myValue", "Expected value is not equal to returned value")
	assert.Equal(versionId, "v1", "Expected versionId was not incremented correctly")
}

func TestUpdatePutSecretValueForExistingKey(t *testing.T) {
	tests := []struct {
		name            string
		initialData     SecretValue
		initialVersion  string
		appConfig       AppConfig
		expectedValue   string
		expectedVersion string
		expectedExists  bool
	}{
		{
			name: "Update existing key",
			initialData: SecretValue{
				"existingKey": "oldValue",
			},
			initialVersion: "v1",
			appConfig: AppConfig{
				Key:   "existingKey",
				Value: "newValue",
			},
			expectedValue:   "newValue",
			expectedVersion: "v2", // Assuming incrementVersionId increments to v2
			expectedExists:  true,
		},
		{
			name: "Add new key",
			initialData: SecretValue{
				"anotherKey": "anotherValue",
			},
			initialVersion: "v2",
			appConfig: AppConfig{
				Key:   "newKey",
				Value: "newValue",
			},
			expectedValue:   "newValue",
			expectedVersion: "v3",
			expectedExists:  false,
		},
		{
			name: "Update json value",
			initialData: SecretValue{
				"existingKey": "false_data",
			},
			initialVersion: "v5",
			appConfig: AppConfig{
				Key:   "existingKey",
				Value: "{\"org.apache.kafka.common.security.scram.ScramLoginModule\":{\"username\":\"moneythor-appuser\",\"password\":\"18a3810-44-5504-a3\"}}",
			},
			expectedValue:   "{\"org.apache.kafka.common.security.scram.ScramLoginModule\":{\"username\":\"moneythor-appuser\",\"password\":\"18a3810-44-5504-a3\"}}",
			expectedVersion: "v6",
			expectedExists:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockSM := &FakeSecretManager{}
			mockSM.setMockData(tt.initialData, tt.initialVersion)

			// Act
			secretValue, versionId, err := mockSM.GetSecretValue(tt.appConfig)
			if err != nil {
				t.Fatalf("unexpected error getting secret value: %v", err)
			}
			exists := keyExistsInMap(secretValue, tt.appConfig.Key)
			versionId = incrementVersionId(versionId)
			secretValue[tt.appConfig.Key] = tt.appConfig.Value
			err = mockSM.PutSecretValue(tt.appConfig, secretValue, versionId)
			if err != nil {
				t.Fatalf("unexpected error putting secret value: %v", err)
			}

			// Assert
			assert := assert.New(t)
			value, ok := mockSM.mockStore[tt.appConfig.Key]
			if !ok {
				t.Fatalf("expected key %q to exist in secretValue map, but it did not", "existingKey")
			}
			assert.Equal(value, tt.expectedValue, "expected value to be %q, got %q", tt.expectedValue, value)
			assert.Equal(versionId, tt.expectedVersion, "expected versionId to be incremented from %q, but it was not", tt.expectedVersion)
			assert.Equal(exists, tt.expectedExists, "expected key to exist in the test")
		})
	}
}

func TestInsertPutSecretValueForNonExistingKey(t *testing.T) {
	tests := []struct {
		name            string
		initialData     SecretValue
		initialVersion  string
		appConfig       AppConfig
		expectedValue   string
		expectedVersion string
		expectedExists  bool
	}{
		{
			name: "Update existing key",
			initialData: SecretValue{
				"existingKey": "oldValue",
			},
			initialVersion: "v1",
			appConfig: AppConfig{
				Key:   "existingKey",
				Value: "newValue",
			},
			expectedValue:   "newValue",
			expectedVersion: "v2", // Assuming incrementVersionId increments to v2
			expectedExists:  true,
		},
		{
			name: "Add new key",
			initialData: SecretValue{
				"anotherKey": "anotherValue",
			},
			initialVersion: "v2",
			appConfig: AppConfig{
				Key:   "newKey",
				Value: "newValue",
			},
			expectedValue:   "newValue",
			expectedVersion: "v3",
			expectedExists:  false,
		},
		{
			name: "Update json value",
			initialData: SecretValue{
				"existingKey": "false_data",
			},
			initialVersion: "v5",
			appConfig: AppConfig{
				Key:   "existingKey",
				Value: "{\"org.apache.kafka.common.security.scram.ScramLoginModule\":{\"username\":\"moneythor-appuser\",\"password\":\"1-44-5504-a3\"}}",
			},
			expectedValue:   "{\"org.apache.kafka.common.security.scram.ScramLoginModule\":{\"username\":\"moneythor-appuser\",\"password\":\"1-44-5504-a3\"}}",
			expectedVersion: "v6",
			expectedExists:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockSM := &FakeSecretManager{}
			mockSM.setMockData(tt.initialData, tt.initialVersion)

			// Act
			secretValue, versionId, err := mockSM.GetSecretValue(tt.appConfig)
			if err != nil {
				t.Fatalf("unexpected error getting secret value: %v", err)
			}
			exists := keyExistsInMap(secretValue, tt.appConfig.Key)
			versionId = incrementVersionId(versionId)
			secretValue[tt.appConfig.Key] = tt.appConfig.Value
			err = mockSM.PutSecretValue(tt.appConfig, secretValue, versionId)
			if err != nil {
				t.Fatalf("unexpected error putting secret value: %v", err)
			}

			// Assert
			assert := assert.New(t)
			value, ok := mockSM.mockStore[tt.appConfig.Key]
			if !ok {
				t.Fatalf("expected key %q to exist in secretValue map, but it did not", "existingKey")
			}
			assert.Equal(value, tt.expectedValue, "expected value to be %q, got %q", tt.expectedValue, value)
			assert.Equal(versionId, tt.expectedVersion, "expected versionId to be incremented from %q, but it was not", tt.expectedVersion)
			assert.Equal(exists, tt.expectedExists, "expected key to exist in the test")
		})
	}
}

func TestBatchPutSecretValueForJsonChunk(t *testing.T) {
	tests := []struct {
		name            string
		initialData     SecretValue
		initialVersion  string
		appConfig       AppConfig
		expectedValue   string
		expectedVersion string
		expectedExists  bool
	}{
		{
			name: "Update existing batch secret",
			initialData: SecretValue{
				"key1": "oldValue1",
				"key2": "oldValue2",
			},
			initialVersion: "v5",
			appConfig: AppConfig{
				Batch: `{"batchKey1": "newValue1", "batchKey2": "newValue2"}`,
			},
			expectedValue:   `{"batchKey1": "newValue1", "batchKey2": "newValue2"}`,
			expectedVersion: "v6",
			expectedExists:  true,
		},
		{
			name:           "Add new keys in batch",
			initialData:    SecretValue{},
			initialVersion: "v2",
			appConfig: AppConfig{
				Batch: `{
  "DATASOURCE_USERNAME": "appuser",
  "DATASOURCE_PASSWORD": "P@$$w234",
  "DATASOURCE_PORT": "5432",
  "DATASOURCE_NAME": "transaction-api",
  "KAFKA_BASIC_AUTH_USERNAME": "read-only-user",
  "KAFKA_BASIC_AUTH_PASSWORD": "read-y-user-",
  "KAFKA_SASL_JAAS_CONFIG": "org.apache.kafka.common.security.scram.ScramLoginModule required username=\"transaction-appuser\" password=\"transaction-taZb1s\";",
  "KAFKA_SSL_TRUSTSTORE_PASSWORD": "KafkaOnsClient",
  "spring.ssl.bundle.jks.internal.keystore.password": "LniOB@v"
}`,
			},
			expectedValue:   `{"DATASOURCE_USERNAME":"appuser","DATASOURCE_PASSWORD":"P@$$w234","DATASOURCE_PORT":"5432","DATASOURCE_NAME":"transaction-api","KAFKA_BASIC_AUTH_USERNAME":"read-only-user","KAFKA_BASIC_AUTH_PASSWORD":"read-y-user-","KAFKA_SASL_JAAS_CONFIG":"org.apache.kafka.common.security.scram.ScramLoginModule required username=\"transaction-appuser\" password=\"transaction-taZb1s\";","KAFKA_SSL_TRUSTSTORE_PASSWORD":"KafkaOnsClient","spring.ssl.bundle.jks.internal.keystore.password":"LniOB@v"}`,
			expectedVersion: "v3",
			expectedExists:  false,
		},
		{
			name:           "Add new keys in batch",
			initialData:    SecretValue{},
			initialVersion: "v6",
			appConfig: AppConfig{
				Batch: `{
  "DATASOURCE_PORT": "5432",
  "DATASOURCE_NAME": "transaction-api",
  "KAFKA_BASIC_AUTH_USERNAME": "read-only-user",
  "KAFKA_BASIC_AUTH_PASSWORD": "read-y-user-",
  "KAFKA_SSL_TRUSTSTORE_PASSWORD": "KafkaOnsClient",
  "spring.ssl.bundle.jks.internal.keystore.password": "LniOB@v"
}`,
			},
			expectedValue:   `{"DATASOURCE_PORT":"5432","DATASOURCE_NAME":"transaction-api","KAFKA_BASIC_AUTH_USERNAME":"read-only-user","KAFKA_BASIC_AUTH_PASSWORD":"read-y-user-","KAFKA_SSL_TRUSTSTORE_PASSWORD":"KafkaOnsClient","spring.ssl.bundle.jks.internal.keystore.password":"LniOB@v"}`,
			expectedVersion: "v7",
			expectedExists:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockSM := &FakeSecretManager{}
			mockSM.setMockData(tt.initialData, tt.initialVersion)

			// Act
			var kmsSecretValue SecretValue
			err := json.Unmarshal([]byte(tt.appConfig.Batch), &kmsSecretValue)
			if err != nil {
				t.Fatalf("unexpected error unmarshaling batch input: %v", err)
			}

			_, versionId, err := mockSM.GetSecretValue(tt.appConfig)
			if err != nil {
				t.Fatalf("unexpected error getting secret value: %v", err)
			}
			versionId = incrementVersionId(versionId)

			err = mockSM.PutSecretValue(tt.appConfig, kmsSecretValue, versionId)
			if err != nil {
				t.Fatalf("unexpected error putting secret value: %v", err)
			}

			// Assert
			assert := assert.New(t)
			actualJSON, err := json.Marshal(mockSM.mockStore)
			if err != nil {
				t.Fatalf("failed to marshal actual map to JSON: %v", err)
			}
			assert.JSONEq(tt.expectedValue, string(actualJSON),
				"expected JSON does not match actual JSON")

			// 2. Compare version
			assert.Equal(tt.expectedVersion, versionId,
				"expected versionId to be %q, got %q", tt.expectedVersion, versionId)
		})
	}
}

func TestInsertShouldSupportRawJSONValue(t *testing.T) {
	// Arrange
	mockSM := &FakeSecretManager{}
	mockSM.setMockData(SecretValue{}, "v2")

	appConfig := AppConfig{
		Key:   "jsonKey",
		Value: `{"raw":"json","nested":{"foo":"bar"}}`,
	}

	// Act
	secretValue, versionId, err := mockSM.GetSecretValue(appConfig)
	if err != nil {
		t.Fatalf("unexpected error getting secret value: %v", err)
	}

	if keyExistsInMap(secretValue, appConfig.Key) {
		t.Fatalf("did not expect key %q to exist, but it does", appConfig.Key)
	}

	// Because we want to store raw JSON, we do not unmarshal `Value`.
	// We assume the user wants to store it as a simple string.
	secretValue[appConfig.Key] = appConfig.Value
	versionId = incrementVersionId(versionId)

	err = mockSM.PutSecretValue(appConfig, secretValue, versionId)
	if err != nil {
		t.Fatalf("unexpected error putting secret value: %v", err)
	}

	// Assert
	gotValue, ok := mockSM.mockStore["jsonKey"]
	if !ok {
		t.Fatalf("expected key %q to exist in secretValue map, but it did not", "jsonKey")
	}

	gotStr, ok := gotValue.(string)
	if !ok {
		t.Fatalf("expected value to be a string, but it was %T", gotValue)
	}

	// Now we can test if that string is valid JSON, but we do not force it to parse.
	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(gotStr), &parsed); err != nil {
		t.Errorf("expected raw JSON string to be valid JSON, but got parse error: %v", err)
	}
}

func TestIncrementVersionId(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantPrefix string
		want       string
	}{
		{
			name:       "starts with v, parseable integer",
			input:      "v1",
			wantPrefix: "v2",
		},
		{
			name:       "starts with v, parseable integer but greater than 1",
			input:      "v99",
			wantPrefix: "v100",
		},
		{
			name: "cannot parse integer => use UUID",
			// if it's "vabc" => parse fails, fallback to UUID
			input: "vabc",
		},
		{
			name:  "no prefix => use UUID",
			input: "randomVersionId",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := incrementVersionId(tt.input)
			if tt.wantPrefix != "" {
				if got != tt.wantPrefix {
					t.Errorf("expected versionId to be %q, got %q", tt.wantPrefix, got)
				}
			} else {
				// we expect a generated UUID
				// you can do a quick check that "got" is not the same as input
				if got == tt.input {
					t.Errorf("expected incrementVersionId to generate a new UUID if parse fails, but got the same string")
				}
				// optionally, check if it "looks" like a UUID:
				parts := strings.Split(got, "-")
				if len(parts) != 5 {
					t.Errorf("expected a generated UUID, got %q", got)
				}
			}
		})
	}
}

// --- HELPER TESTS FOR keyExistsInMap & incrementVersionId -----

func TestKeyExistsInMap(t *testing.T) {
	secretMap := SecretValue{
		"foo": "bar",
	}
	if !keyExistsInMap(secretMap, "foo") {
		t.Error("expected 'foo' to exist in map, but keyExistsInMap returned false")
	}
	if keyExistsInMap(secretMap, "missing") {
		t.Error("expected 'missing' not to exist in map, but keyExistsInMap returned true")
	}
}

// (No changes to the incrementVersionId / keyExistsInMap functions themselves.)
// We simply replicate them here for clarity, or we rely on them from main.go:

func TestIncrementVersionIdEdgeCase(t *testing.T) {
	// If the numeric part is something odd (like v0 or negative?), verify fallback to UUID
	got := incrementVersionId("v0")
	// we expect parse 0 => it’s not >= 1, so fallback to UUID
	if strings.HasPrefix(got, "v") {
		t.Errorf("expected a UUID fallback for v0, got %q", got)
	}
}

// This ensures we don’t break any corner cases with large ints
func TestIncrementVersionIdLargeInt(t *testing.T) {
	input := "v999999999"
	got := incrementVersionId(input)
	want := "v1000000000"
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
