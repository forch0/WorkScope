package connectors

import "fmt"

// Factory builds a connector from a data source's config + credentials.
type Factory func(cfg Config) (Connector, error)

// Registry maps provider names to factories. Register at init time.
type Registry struct {
	factories map[string]Factory
}

func NewRegistry() *Registry {
	return &Registry{factories: make(map[string]Factory)}
}

func (r *Registry) Register(provider string, f Factory) {
	r.factories[provider] = f
}

func (r *Registry) Providers() []string {
	out := make([]string, 0, len(r.factories))
	for p := range r.factories {
		out = append(out, p)
	}
	return out
}

func (r *Registry) Build(cfg Config) (Connector, error) {
	f, ok := r.factories[cfg.Provider]
	if !ok {
		return nil, fmt.Errorf("no connector registered for provider %q", cfg.Provider)
	}
	return f(cfg)
}

func (r *Registry) Has(provider string) bool {
	_, ok := r.factories[provider]
	return ok
}
