package encryption

import (
	"fmt"
	"sync"
)

// SecurityHandlerFactoryInstance is the singleton instance of the factory.
//
// Port of SecurityHandlerFactory.INSTANCE.
var SecurityHandlerFactoryInstance = newSecurityHandlerFactory()

// SecurityHandlerFactory manufactures security handlers.
//
// Port of org.apache.pdfbox.pdmodel.encryption.SecurityHandlerFactory, which
// keeps a class per name and per policy class and builds one by reflection. Go
// has no such constructor lookup, so the registry keeps the two constructor
// functions instead; registerHandler takes them where Java takes the classes.
//
// Java's Constructor.newInstance throws IllegalArgumentException for a policy
// of the wrong class; the two constructors registered here panic, naming the
// type found, where their policy is not the one they were registered for.
type SecurityHandlerFactory struct {
	mu              sync.Mutex
	nameToHandler   map[string]func() SecurityHandler
	policyToHandler map[string]func(policy ProtectionPolicy) SecurityHandler
}

func newSecurityHandlerFactory() *SecurityHandlerFactory {
	f := &SecurityHandlerFactory{
		nameToHandler:   map[string]func() SecurityHandler{},
		policyToHandler: map[string]func(ProtectionPolicy) SecurityHandler{},
	}
	f.mustRegisterHandler(StandardSecurityHandlerFilter,
		func() SecurityHandler { return NewStandardSecurityHandler() },
		(&StandardProtectionPolicy{}).policyKey(),
		func(policy ProtectionPolicy) SecurityHandler {
			standardPolicy, isStandard := policy.(*StandardProtectionPolicy)
			if !isStandard {
				panic(fmt.Sprintf("encryption: %T is not a *StandardProtectionPolicy", policy))
			}
			return NewStandardSecurityHandlerOfPolicy(standardPolicy)
		})
	f.mustRegisterHandler(PublicKeySecurityHandlerFilter,
		func() SecurityHandler { return NewPublicKeySecurityHandler() },
		(&PublicKeyProtectionPolicy{}).policyKey(),
		func(policy ProtectionPolicy) SecurityHandler {
			publicKeyPolicy, isPublicKey := policy.(*PublicKeyProtectionPolicy)
			if !isPublicKey {
				panic(fmt.Sprintf("encryption: %T is not a *PublicKeyProtectionPolicy", policy))
			}
			return NewPublicKeySecurityHandlerOfPolicy(publicKeyPolicy)
		})
	return f
}

// RegisterHandler registers a security handler.
//
// If the given filter name or the given policy is already registered, an error
// is returned; Java throws IllegalStateException. Java's javadoc promises both
// ("If another handler was previously registered for the same filter name or
// for the same policy name, an exception is thrown"), and its code checks both
// since PDFBOX-6321; it checked only nameToHandler before.
func (f *SecurityHandlerFactory) RegisterHandler(name string,
	newForFilter func() SecurityHandler, policyKey string,
	newForPolicy func(ProtectionPolicy) SecurityHandler) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, present := f.nameToHandler[name]; present {
		return fmt.Errorf("The security handler name is already registered")
	}
	if _, present := f.policyToHandler[policyKey]; present {
		return fmt.Errorf("The security handler policy is already registered")
	}
	f.nameToHandler[name] = newForFilter
	f.policyToHandler[policyKey] = newForPolicy
	return nil
}

func (f *SecurityHandlerFactory) mustRegisterHandler(name string,
	newForFilter func() SecurityHandler, policyKey string,
	newForPolicy func(ProtectionPolicy) SecurityHandler) {
	if err := f.RegisterHandler(name, newForFilter, policyKey, newForPolicy); err != nil {
		panic(err)
	}
}

// NewSecurityHandlerForPolicy returns a new security handler for the given
// protection policy, or nil where none is registered for it.
func (f *SecurityHandlerFactory) NewSecurityHandlerForPolicy(
	policy ProtectionPolicy) SecurityHandler {
	f.mu.Lock()
	newForPolicy, present := f.policyToHandler[policy.policyKey()]
	f.mu.Unlock()
	if !present {
		return nil
	}
	return newForPolicy(policy)
}

// NewSecurityHandlerForFilter returns a new security handler for the given
// /Filter name, or nil where none is registered under it.
func (f *SecurityHandlerFactory) NewSecurityHandlerForFilter(name string) SecurityHandler {
	f.mu.Lock()
	newForFilter, present := f.nameToHandler[name]
	f.mu.Unlock()
	if !present {
		return nil
	}
	return newForFilter()
}
