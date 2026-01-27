package category

import (
	"context"
	"encoding/json"
	"testing"
)

func TestFunctorBasic(t *testing.T) {
	f := NewFunctor("test", "A", "B")

	if f.Name != "test" {
		t.Errorf("expected name 'test', got '%s'", f.Name)
	}

	if f.SourceDomain != "A" {
		t.Errorf("expected source 'A', got '%s'", f.SourceDomain)
	}

	if f.TargetDomain != "B" {
		t.Errorf("expected target 'B', got '%s'", f.TargetDomain)
	}
}

func TestFunctorTypeMapping(t *testing.T) {
	f := NewFunctor("nat_to_int", "Nat", "Int").
		MapType("Nat", "Int")

	expr := json.RawMessage(`"Nat"`)
	result, err := f.Apply(expr)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	var resultStr string
	json.Unmarshal(result, &resultStr)

	if resultStr != "Int" {
		t.Errorf("expected 'Int', got '%s'", resultStr)
	}
}

func TestFunctorOperationMapping(t *testing.T) {
	f := NewFunctor("test", "A", "B").
		MapOp("add", "plus").
		MapOp("sub", "minus")

	// Transform {"add": [1, 2]} -> {"plus": [1, 2]}
	expr := json.RawMessage(`{"add": [{"nat": 1}, {"nat": 2}]}`)
	result, err := f.Apply(expr)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	var data map[string]interface{}
	json.Unmarshal(result, &data)

	if _, ok := data["plus"]; !ok {
		t.Errorf("expected 'plus' operation in result: %s", result)
	}

	if _, ok := data["add"]; ok {
		t.Error("'add' should have been replaced")
	}
}

func TestFunctorCompose(t *testing.T) {
	f := NewFunctor("a_to_b", "A", "B").
		MapType("TypeA", "TypeB")

	g := NewFunctor("b_to_c", "B", "C").
		MapType("TypeB", "TypeC")

	composed, err := f.Compose(g)
	if err != nil {
		t.Fatalf("Compose failed: %v", err)
	}

	if composed.SourceDomain != "A" {
		t.Errorf("expected source 'A', got '%s'", composed.SourceDomain)
	}

	if composed.TargetDomain != "C" {
		t.Errorf("expected target 'C', got '%s'", composed.TargetDomain)
	}

	// Check composed type mapping
	if composed.TypeMap["TypeA"] != "TypeC" {
		t.Errorf("expected TypeA -> TypeC, got %s", composed.TypeMap["TypeA"])
	}
}

func TestFunctorComposeError(t *testing.T) {
	f := NewFunctor("a_to_b", "A", "B")
	g := NewFunctor("c_to_d", "C", "D") // Incompatible

	_, err := f.Compose(g)
	if err == nil {
		t.Error("expected error for incompatible functors")
	}
}

func TestFunctorRegistry(t *testing.T) {
	registry := NewFunctorRegistry()

	f := NewFunctor("nat_to_int", "Nat", "Int")
	err := registry.Register(f)
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	retrieved := registry.Get("nat_to_int")
	if retrieved == nil {
		t.Error("expected to retrieve functor")
	}

	if retrieved.Name != "nat_to_int" {
		t.Errorf("expected name 'nat_to_int', got '%s'", retrieved.Name)
	}
}

func TestFunctorRegistryFindRoute(t *testing.T) {
	registry := NewFunctorRegistry()

	registry.Register(NewFunctor("nat_to_int", "Nat", "Int"))
	registry.Register(NewFunctor("int_to_rat", "Int", "Rat"))

	// Direct route
	direct := registry.FindRoute("Nat", "Int")
	if direct == nil {
		t.Error("expected to find direct route Nat -> Int")
	}

	// No direct route
	noRoute := registry.FindRoute("Nat", "Rat")
	if noRoute != nil {
		t.Error("expected no direct route Nat -> Rat")
	}
}

func TestFunctorRegistryFindPath(t *testing.T) {
	registry := NewFunctorRegistry()

	registry.Register(NewFunctor("nat_to_int", "Nat", "Int"))
	registry.Register(NewFunctor("int_to_rat", "Int", "Rat"))

	// Path through Int
	path := registry.FindPath("Nat", "Rat")
	if path == nil {
		t.Fatal("expected to find path Nat -> Int -> Rat")
	}

	if len(path) != 2 {
		t.Errorf("expected path length 2, got %d", len(path))
	}

	if path[0].Name != "nat_to_int" {
		t.Errorf("expected first functor 'nat_to_int', got '%s'", path[0].Name)
	}

	if path[1].Name != "int_to_rat" {
		t.Errorf("expected second functor 'int_to_rat', got '%s'", path[1].Name)
	}
}

func TestTransferEngine(t *testing.T) {
	registry := CreateStandardFunctors()
	engine := NewTransferEngine(registry, DefaultTransferConfig())

	// Transfer a simple spec from Nat to Int
	spec := json.RawMessage(`{
		"name": "countdown",
		"state": "Nat",
		"inv": {"const": true},
		"goal": {"eq": [{"var": "s"}, {"nat": 0}]},
		"step": {"pred": {"var": "s"}},
		"metric": {"var": "s"}
	}`)

	ctx := context.Background()
	result, err := engine.Transfer(ctx, spec, "Nat", "Int")
	if err != nil {
		t.Fatalf("Transfer failed: %v", err)
	}

	if !result.Success {
		t.Errorf("transfer should succeed: %s", result.Error)
	}

	if result.SourceDomain != "Nat" {
		t.Errorf("expected source 'Nat', got '%s'", result.SourceDomain)
	}

	if result.TargetDomain != "Int" {
		t.Errorf("expected target 'Int', got '%s'", result.TargetDomain)
	}

	// Check transformed spec
	var transformed map[string]interface{}
	json.Unmarshal(result.TransformedSpec, &transformed)

	if transformed["state"] != "Int" {
		t.Errorf("expected state 'Int', got '%v'", transformed["state"])
	}

	t.Logf("Transformed spec: %s", result.TransformedSpec)
}

func TestTransferEngineMultiHop(t *testing.T) {
	registry := CreateStandardFunctors()
	engine := NewTransferEngine(registry, DefaultTransferConfig())

	// Transfer from Nat to Rat (requires Nat -> Int -> Rat)
	spec := json.RawMessage(`{
		"name": "simple",
		"state": "Nat",
		"inv": {"const": true},
		"goal": {"eq": [{"var": "s"}, {"nat": 0}]}
	}`)

	ctx := context.Background()
	result, err := engine.Transfer(ctx, spec, "Nat", "Rat")
	if err != nil {
		t.Fatalf("Transfer failed: %v", err)
	}

	if !result.Success {
		t.Errorf("transfer should succeed: %s", result.Error)
	}

	if len(result.FunctorPath) != 2 {
		t.Errorf("expected 2-hop path, got %d: %v", len(result.FunctorPath), result.FunctorPath)
	}

	// Check state was transformed through the chain
	var transformed map[string]interface{}
	json.Unmarshal(result.TransformedSpec, &transformed)

	if transformed["state"] != "Rat" {
		t.Errorf("expected state 'Rat', got '%v'", transformed["state"])
	}
}

func TestTransferEngineNoPath(t *testing.T) {
	registry := NewFunctorRegistry()
	registry.Register(NewFunctor("a_to_b", "A", "B"))

	engine := NewTransferEngine(registry, DefaultTransferConfig())

	spec := json.RawMessage(`{"name": "test", "state": "X"}`)

	ctx := context.Background()
	_, err := engine.Transfer(ctx, spec, "X", "Y")
	if err == nil {
		t.Error("expected error for no path")
	}
}

func TestTransferEngineCache(t *testing.T) {
	registry := CreateStandardFunctors()
	config := DefaultTransferConfig()
	config.EnableCaching = true
	engine := NewTransferEngine(registry, config)

	spec := json.RawMessage(`{"name": "test", "state": "Nat"}`)

	ctx := context.Background()

	// First transfer
	engine.Transfer(ctx, spec, "Nat", "Int")

	stats1 := engine.GetStats()
	if stats1.CacheHits != 0 {
		t.Errorf("expected 0 cache hits initially, got %d", stats1.CacheHits)
	}

	// Second transfer (should hit cache)
	engine.Transfer(ctx, spec, "Nat", "Int")

	stats2 := engine.GetStats()
	if stats2.CacheHits != 1 {
		t.Errorf("expected 1 cache hit, got %d", stats2.CacheHits)
	}
}

func TestCanTransfer(t *testing.T) {
	registry := CreateStandardFunctors()
	engine := NewTransferEngine(registry, DefaultTransferConfig())

	// Should be able to transfer Nat -> Int
	if !engine.CanTransfer("Nat", "Int") {
		t.Error("should be able to transfer Nat -> Int")
	}

	// Should be able to transfer Nat -> Rat (via Int)
	if !engine.CanTransfer("Nat", "Rat") {
		t.Error("should be able to transfer Nat -> Rat")
	}

	// Should not be able to transfer to unknown domain
	if engine.CanTransfer("Nat", "Unknown") {
		t.Error("should not be able to transfer to unknown domain")
	}
}

func TestNatToIntFunctor(t *testing.T) {
	f := NatToIntFunctor()

	// Test pred transformation
	expr := json.RawMessage(`{"pred": {"var": "x"}}`)
	result, err := f.Apply(expr)
	if err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	var data map[string]interface{}
	json.Unmarshal(result, &data)

	// Should have transformed pred to sub
	if _, ok := data["sub"]; !ok {
		t.Errorf("expected 'sub' in result: %s", result)
	}

	t.Logf("pred transformed: %s", result)
}

func TestFunctorValidation(t *testing.T) {
	tests := []struct {
		name    string
		functor *Functor
		wantErr bool
	}{
		{
			name:    "valid functor",
			functor: NewFunctor("test", "A", "B"),
			wantErr: false,
		},
		{
			name: "missing name",
			functor: &Functor{
				SourceDomain: "A",
				TargetDomain: "B",
			},
			wantErr: true,
		},
		{
			name: "missing source",
			functor: &Functor{
				Name:         "test",
				TargetDomain: "B",
			},
			wantErr: true,
		},
		{
			name: "missing target",
			functor: &Functor{
				Name:         "test",
				SourceDomain: "A",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.functor.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFunctorRegistryListDomains(t *testing.T) {
	registry := CreateStandardFunctors()

	domains := registry.ListDomains()
	if len(domains) == 0 {
		t.Error("expected some domains")
	}

	// Check that expected domains are present
	domainSet := make(map[string]bool)
	for _, d := range domains {
		domainSet[d] = true
	}

	for _, expected := range []string{"Nat", "Int", "Rat", "List", "Set", "Bool"} {
		if !domainSet[expected] {
			t.Errorf("expected domain '%s' to be listed", expected)
		}
	}
}

func TestTransferStats(t *testing.T) {
	registry := CreateStandardFunctors()
	engine := NewTransferEngine(registry, DefaultTransferConfig())

	ctx := context.Background()

	// Successful transfer
	spec := json.RawMessage(`{"name": "test", "state": "Nat"}`)
	engine.Transfer(ctx, spec, "Nat", "Int")

	stats := engine.GetStats()
	if stats.TotalTransfers != 1 {
		t.Errorf("expected 1 total transfer, got %d", stats.TotalTransfers)
	}

	if stats.SuccessfulTransfers != 1 {
		t.Errorf("expected 1 successful transfer, got %d", stats.SuccessfulTransfers)
	}
}
