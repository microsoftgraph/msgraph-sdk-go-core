package msgraphgocore

import (
	abstractions "github.com/microsoft/kiota-abstractions-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"strconv"
	"sync"
	"testing"
)

func TestRegistration(t *testing.T) {
	errorMapping := abstractions.ErrorMappings{}
	err := RegisterError(BatchRequestErrorRegistryKey, errorMapping)
	require.NoError(t, err)
	err = RegisterError(BatchRequestErrorRegistryKey, errorMapping)
	assert.Equal(t, err.Error(), "object Factory already register")

	err = DeRegisterError(BatchRequestErrorRegistryKey)
	require.NoError(t, err)
	err = DeRegisterError(BatchRequestErrorRegistryKey)
	assert.Equal(t, err.Error(), "object Factory does not exist register")
}

func TestRegistryConcurrentAccess(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		key := "concurrent-" + strconv.Itoa(i)
		wg.Add(1)
		go func() {
			defer wg.Done()
			assert.NoError(t, RegisterError(key, abstractions.ErrorMappings{}))
			_, found := GetErrorFactoryFromRegistry(key)
			assert.True(t, found)
			assert.NoError(t, DeRegisterError(key))
		}()
	}
	wg.Wait()
}

func TestRegistryRegisterSameKeyConcurrently(t *testing.T) {
	const key = "concurrent-same-key"
	defer func() { _ = DeRegisterError(key) }()

	var wg sync.WaitGroup
	results := make(chan error, 50)
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- RegisterError(key, abstractions.ErrorMappings{})
		}()
	}
	wg.Wait()
	close(results)

	registered := 0
	for err := range results {
		if err == nil {
			registered++
		}
	}
	assert.Equal(t, 1, registered)
}
