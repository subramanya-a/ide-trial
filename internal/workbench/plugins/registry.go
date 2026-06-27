package plugins

import "sort"

type Registry struct {
	registered map[string]struct{}
}

func NewRegistry() *Registry {
	return &Registry{
		registered: make(map[string]struct{}),
	}
}

func (r *Registry) Register(pluginID string) {
	if pluginID == "" {
		return
	}
	r.registered[pluginID] = struct{}{}
}

func (r *Registry) List() []string {
	result := make([]string, 0, len(r.registered))
	for pluginID := range r.registered {
		result = append(result, pluginID)
	}
	sort.Strings(result)
	return result
}
