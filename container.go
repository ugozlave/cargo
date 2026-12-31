package cargo

import (
	"fmt"
	"sync"
)

type ServiceCollection struct {
	services map[string][]*Service
}

func NewServiceCollection() *ServiceCollection {
	return &ServiceCollection{
		services: make(map[string][]*Service),
	}
}

func (c *ServiceCollection) Register(key string, value string, builder Builder[any]) {
	if key == "" {
		panic(ErrEmptyKey)
	}
	if value == "" {
		panic(ErrEmptyValue)
	}
	if builder == nil {
		panic(ErrNilBuilder)
	}
	c.services[key] = append(c.services[key], &Service{Build: builder, Type: value})
}

func (c *ServiceCollection) Unregister(key string) {
	delete(c.services, key)
}

func (c *ServiceCollection) Clear() {
	c.services = make(map[string][]*Service)
}

func (c *ServiceCollection) Has(key string) bool {
	services, ok := c.services[key]
	count := len(services)
	if !ok || count < 1 {
		return false
	}
	return true
}

func (c *ServiceCollection) HasValue(key string, value string) bool {
	for _, service := range c.services[key] {
		if service.Type == value {
			return true
		}
	}
	return false
}

func (c *ServiceCollection) Keys() []string {
	keys := make([]string, 0, len(c.services))
	for key := range c.services {
		keys = append(keys, key)
	}
	return keys
}

func (c *ServiceCollection) Inspect() {
	fmt.Println("Services:")
	for key, services := range c.services {
		fmt.Printf(".   %v:\n", key)
		for _, service := range services {
			fmt.Printf("    .   %v\n", service.Type)
		}
	}
}

type ServiceBuilder struct {
	collection *ServiceCollection
}

func NewServiceBuilder(collection *ServiceCollection) *ServiceBuilder {
	return &ServiceBuilder{
		collection: collection,
	}
}

func (b *ServiceBuilder) Get(ctx BuilderContext, key string, value ...string) any {
	services, ok := b.collection.services[key]
	count := len(services)
	if !ok || count < 1 {
		return nil
	}
	var builder Builder[any] = nil
	switch len(value) {
	case 0:
		builder = services[count-1].Build
	default:
		for _, s := range services {
			v := value[0]
			if s.Type == v {
				builder = s.Build
			}
		}
	}
	if builder == nil {
		return nil
	}
	return builder(ctx)
}

func (b *ServiceBuilder) All(ctx BuilderContext, key string) []any {
	services, ok := b.collection.services[key]
	if !ok {
		return []any{}
	}
	instances := make([]any, 0, len(services))
	for _, s := range services {
		instances = append(instances, b.Get(ctx, key, s.Type))
	}
	return instances
}

type ServiceProvider struct {
	name       string
	collection *ServiceCollection
	instances  map[string]map[string]any
	mutex      sync.RWMutex
}

func NewServiceProvider(name string, collection *ServiceCollection) *ServiceProvider {
	return &ServiceProvider{
		name:       name,
		collection: collection,
		instances:  make(map[string]map[string]any),
	}
}

func (p *ServiceProvider) Get(ctx BuilderContext, key string, value ...string) any {
	services, ok := p.collection.services[key]
	count := len(services)
	if !ok || count < 1 {
		return nil
	}
	var service *Service = nil
	switch len(value) {
	case 0:
		service = services[count-1]
	default:
		for _, s := range services {
			if s.Type == value[0] {
				service = s
			}
		}
	}
	if service == nil {
		return nil
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	instances, ok := p.instances[key]
	if !ok {
		instances = make(map[string]any)
		p.instances[key] = instances
	}
	v := service.Type
	instance, ok := instances[v]
	if !ok {
		instance = service.Build(ctx)
		p.instances[key][v] = instance
	}
	return instance
}

func (p *ServiceProvider) All(ctx BuilderContext, key string) []any {
	services, ok := p.collection.services[key]
	if !ok {
		return []any{}
	}
	instances := make([]any, 0, len(services))
	for _, s := range services {
		instances = append(instances, p.Get(ctx, key, s.Type))
	}
	return instances
}

func (p *ServiceProvider) Close() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	for _, instances := range p.instances {
		for _, instance := range instances {
			if closer, ok := instance.(Closer); ok {
				closer.Close()
			}
			instance = nil
		}
	}
	p.instances = make(map[string]map[string]any)
}

func (p *ServiceProvider) Inspect() {
	p.mutex.RLock()
	defer p.mutex.RUnlock()
	fmt.Printf("%v:\n", p.name)
	for key, instances := range p.instances {
		fmt.Printf(".   %v:\n", key)
		for value := range instances {
			fmt.Printf("    .   %v\n", value)
		}
	}
}

type Container struct {
	Collection *ServiceCollection
}

func New() *Container {
	return &Container{
		Collection: NewServiceCollection(),
	}
}

func (c *Container) CreateScope(name string) *ServiceProvider {
	return NewServiceProvider(name, c.Collection)
}
