package msgraphgocore

import (
	"errors"
	abstractions "github.com/microsoft/kiota-abstractions-go"
	"sync"
)

type errorRegistry struct {
	lock     sync.RWMutex
	registry map[string]abstractions.ErrorMappings
}

// singleInstance is created at package initialization, so it needs no lazy setup
var singleInstance = &errorRegistry{
	registry: make(map[string]abstractions.ErrorMappings),
}

func RegisterError(key string, value abstractions.ErrorMappings) error {
	singleInstance.lock.Lock()
	defer singleInstance.lock.Unlock()
	_, found := singleInstance.registry[key]
	if !found {
		singleInstance.registry[key] = value
		return nil
	} else {
		return errors.New("object Factory already register")
	}
}

func DeRegisterError(key string) error {
	singleInstance.lock.Lock()
	defer singleInstance.lock.Unlock()
	_, found := singleInstance.registry[key]
	if found {
		delete(singleInstance.registry, key)
		return nil
	} else {
		return errors.New("object Factory does not exist register")
	}
}

func GetErrorFactoryFromRegistry(key string) (abstractions.ErrorMappings, bool) {
	singleInstance.lock.RLock()
	defer singleInstance.lock.RUnlock()
	item, found := singleInstance.registry[key]
	return item, found
}
