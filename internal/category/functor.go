// Package category provides categorical abstractions for domain transfer.
package category

import (
	"encoding/json"
	"fmt"
	"sync"
)

// Functor represents a mapping between categories (domains).
// In our context, it maps specifications and proofs from one domain to another.
type Functor struct {
	// Name identifies this functor.
	Name string

	// SourceDomain is the source domain.
	SourceDomain string

	// TargetDomain is the target domain.
	TargetDomain string

	// TypeMap maps types from source to target.
	TypeMap map[string]string

	// OpMap maps operations from source to target.
	OpMap map[string]OperationMapping

	// ExprTransforms are expression-level transformations.
	ExprTransforms []ExprTransform

	// Preserves lists properties preserved by this functor.
	Preserves []string

	// Metadata holds additional information.
	Metadata map[string]interface{}
}

// OperationMapping describes how an operation maps between domains.
type OperationMapping struct {
	// SourceOp is the operation in the source domain.
	SourceOp string

	// TargetOp is the operation in the target domain.
	TargetOp string

	// ArgTransform describes how arguments are transformed.
	// nil means identity mapping.
	ArgTransform func([]json.RawMessage) ([]json.RawMessage, error)

	// PreCondition that must hold for this mapping to apply.
	PreCondition func(json.RawMessage) bool

	// PostCondition that the result must satisfy.
	PostCondition func(json.RawMessage) bool
}

// ExprTransform is a high-level expression transformation.
type ExprTransform struct {
	// Name identifies this transform.
	Name string

	// Pattern to match in source domain.
	Pattern json.RawMessage

	// Template for target domain.
	Template json.RawMessage

	// Condition for when this transform applies.
	Condition func(map[string]json.RawMessage) bool
}

// NewFunctor creates a new functor between domains.
func NewFunctor(name, source, target string) *Functor {
	return &Functor{
		Name:           name,
		SourceDomain:   source,
		TargetDomain:   target,
		TypeMap:        make(map[string]string),
		OpMap:          make(map[string]OperationMapping),
		ExprTransforms: make([]ExprTransform, 0),
		Preserves:      make([]string, 0),
		Metadata:       make(map[string]interface{}),
	}
}

// MapType adds a type mapping.
func (f *Functor) MapType(source, target string) *Functor {
	f.TypeMap[source] = target
	return f
}

// MapOp adds an operation mapping.
func (f *Functor) MapOp(source, target string) *Functor {
	f.OpMap[source] = OperationMapping{
		SourceOp: source,
		TargetOp: target,
	}
	return f
}

// MapOpWithTransform adds an operation mapping with argument transformation.
func (f *Functor) MapOpWithTransform(source, target string, transform func([]json.RawMessage) ([]json.RawMessage, error)) *Functor {
	f.OpMap[source] = OperationMapping{
		SourceOp:     source,
		TargetOp:     target,
		ArgTransform: transform,
	}
	return f
}

// AddTransform adds an expression transform.
func (f *Functor) AddTransform(name string, pattern, template json.RawMessage) *Functor {
	f.ExprTransforms = append(f.ExprTransforms, ExprTransform{
		Name:     name,
		Pattern:  pattern,
		Template: template,
	})
	return f
}

// SetPreserves sets the properties preserved by this functor.
func (f *Functor) SetPreserves(props ...string) *Functor {
	f.Preserves = props
	return f
}

// Apply applies the functor to transform an expression.
func (f *Functor) Apply(expr json.RawMessage) (json.RawMessage, error) {
	var data interface{}
	if err := json.Unmarshal(expr, &data); err != nil {
		return nil, err
	}

	result, err := f.transformValue(data)
	if err != nil {
		return nil, err
	}

	return json.Marshal(result)
}

// transformValue recursively transforms a value.
func (f *Functor) transformValue(val interface{}) (interface{}, error) {
	switch v := val.(type) {
	case map[string]interface{}:
		return f.transformMap(v)
	case []interface{}:
		return f.transformArray(v)
	case string:
		// Check if it's a type reference
		if mapped, ok := f.TypeMap[v]; ok {
			return mapped, nil
		}
		return v, nil
	default:
		return v, nil
	}
}

// transformMap transforms a map (expression node).
func (f *Functor) transformMap(m map[string]interface{}) (interface{}, error) {
	result := make(map[string]interface{})

	for key, val := range m {
		// Check for operation mapping
		if mapping, ok := f.OpMap[key]; ok {
			transformedVal, err := f.transformValue(val)
			if err != nil {
				return nil, err
			}

			// Apply argument transform if present
			if mapping.ArgTransform != nil {
				if args, ok := transformedVal.([]interface{}); ok {
					// Convert to json.RawMessage for transform
					jsonArgs := make([]json.RawMessage, len(args))
					for i, arg := range args {
						jsonArgs[i], _ = json.Marshal(arg)
					}
					transformed, err := mapping.ArgTransform(jsonArgs)
					if err != nil {
						return nil, err
					}
					// Convert back
					newArgs := make([]interface{}, len(transformed))
					for i, t := range transformed {
						var a interface{}
						json.Unmarshal(t, &a)
						newArgs[i] = a
					}
					transformedVal = newArgs
				}
			}

			result[mapping.TargetOp] = transformedVal
		} else {
			// No mapping, recurse
			transformedVal, err := f.transformValue(val)
			if err != nil {
				return nil, err
			}
			result[key] = transformedVal
		}
	}

	return result, nil
}

// transformArray transforms an array.
func (f *Functor) transformArray(arr []interface{}) ([]interface{}, error) {
	result := make([]interface{}, len(arr))
	for i, elem := range arr {
		transformed, err := f.transformValue(elem)
		if err != nil {
			return nil, err
		}
		result[i] = transformed
	}
	return result, nil
}

// TransformSpec transforms a specification from source to target domain.
func (f *Functor) TransformSpec(spec json.RawMessage) (json.RawMessage, error) {
	var data map[string]interface{}
	if err := json.Unmarshal(spec, &data); err != nil {
		return nil, err
	}

	result := make(map[string]interface{})

	// Transform name (append suffix to indicate transformation)
	if name, ok := data["name"].(string); ok {
		result["name"] = name + "_" + f.TargetDomain
	}

	// Transform state type
	if state, ok := data["state"].(string); ok {
		if mapped, ok := f.TypeMap[state]; ok {
			result["state"] = mapped
		} else {
			result["state"] = state
		}
	}

	// Transform expressions
	for _, field := range []string{"inv", "goal", "step", "metric"} {
		if val, ok := data[field]; ok {
			valJSON, _ := json.Marshal(val)
			transformed, err := f.Apply(valJSON)
			if err != nil {
				return nil, fmt.Errorf("transforming %s: %w", field, err)
			}
			var transformedVal interface{}
			json.Unmarshal(transformed, &transformedVal)
			result[field] = transformedVal
		}
	}

	return json.Marshal(result)
}

// Compose composes this functor with another (f then g).
func (f *Functor) Compose(g *Functor) (*Functor, error) {
	if f.TargetDomain != g.SourceDomain {
		return nil, fmt.Errorf("cannot compose: %s -> %s with %s -> %s",
			f.SourceDomain, f.TargetDomain, g.SourceDomain, g.TargetDomain)
	}

	composed := NewFunctor(
		f.Name+"_then_"+g.Name,
		f.SourceDomain,
		g.TargetDomain,
	)

	// Compose type maps
	for src, mid := range f.TypeMap {
		if tgt, ok := g.TypeMap[mid]; ok {
			composed.TypeMap[src] = tgt
		} else {
			composed.TypeMap[src] = mid
		}
	}

	// Compose operation maps
	for src, midMap := range f.OpMap {
		if tgtMap, ok := g.OpMap[midMap.TargetOp]; ok {
			composed.OpMap[src] = OperationMapping{
				SourceOp: src,
				TargetOp: tgtMap.TargetOp,
				// Compose transforms would be more complex
			}
		} else {
			composed.OpMap[src] = midMap
		}
	}

	return composed, nil
}

// Validate checks if the functor is well-defined.
func (f *Functor) Validate() error {
	if f.Name == "" {
		return fmt.Errorf("functor name is required")
	}
	if f.SourceDomain == "" {
		return fmt.Errorf("source domain is required")
	}
	if f.TargetDomain == "" {
		return fmt.Errorf("target domain is required")
	}
	return nil
}

// FunctorRegistry manages a collection of functors.
type FunctorRegistry struct {
	mu       sync.RWMutex
	functors map[string]*Functor
	// Index by source -> target for quick lookup
	byRoute map[string]map[string]*Functor
}

// NewFunctorRegistry creates a new functor registry.
func NewFunctorRegistry() *FunctorRegistry {
	return &FunctorRegistry{
		functors: make(map[string]*Functor),
		byRoute:  make(map[string]map[string]*Functor),
	}
}

// Register adds a functor to the registry.
func (r *FunctorRegistry) Register(f *Functor) error {
	if err := f.Validate(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.functors[f.Name] = f

	// Index by route
	if r.byRoute[f.SourceDomain] == nil {
		r.byRoute[f.SourceDomain] = make(map[string]*Functor)
	}
	r.byRoute[f.SourceDomain][f.TargetDomain] = f

	return nil
}

// Get retrieves a functor by name.
func (r *FunctorRegistry) Get(name string) *Functor {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.functors[name]
}

// FindRoute finds a functor from source to target domain.
func (r *FunctorRegistry) FindRoute(source, target string) *Functor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if routes, ok := r.byRoute[source]; ok {
		return routes[target]
	}
	return nil
}

// FindPath finds a path of functors from source to target.
// Returns nil if no path exists.
func (r *FunctorRegistry) FindPath(source, target string) []*Functor {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// BFS to find shortest path
	type state struct {
		domain string
		path   []*Functor
	}

	visited := make(map[string]bool)
	queue := []state{{domain: source, path: nil}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current.domain == target {
			return current.path
		}

		if visited[current.domain] {
			continue
		}
		visited[current.domain] = true

		if routes, ok := r.byRoute[current.domain]; ok {
			for nextDomain, functor := range routes {
				newPath := append([]*Functor{}, current.path...)
				newPath = append(newPath, functor)
				queue = append(queue, state{
					domain: nextDomain,
					path:   newPath,
				})
			}
		}
	}

	return nil
}

// List returns all registered functor names.
func (r *FunctorRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.functors))
	for name := range r.functors {
		names = append(names, name)
	}
	return names
}

// ListDomains returns all domains that have functors.
func (r *FunctorRegistry) ListDomains() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	domains := make(map[string]bool)
	for _, f := range r.functors {
		domains[f.SourceDomain] = true
		domains[f.TargetDomain] = true
	}

	result := make([]string, 0, len(domains))
	for d := range domains {
		result = append(result, d)
	}
	return result
}
