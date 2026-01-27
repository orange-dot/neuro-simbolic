# Plan: Hard Specifications with Inductive Proofs

## Summary

Proširiti SVM framework za podršku `List Nat` i `Nat × Nat` state types sa adaptive proof generation, omogućavajući specifikacije koje zahtevaju induktivne dokaze umesto trivijalnih `simp/omega` rešenja.

## Current State Analysis

### Što trenutno radi:
- `State` field u IR se direktno kopira u Lean (`State := Nat`)
- Auto-proofs koriste fiksne taktike: `simp_all`, `rfl`, `omega`
- List operacije postoje u IR (`ExprList`, `ExprConcat`, `ExprLen`, etc.) ali nisu testirane sa List state
- SpecDSL.lean nema helper leme za List indukciju

### Zašto je ovo problem:
- `simp_all` + `omega` rešavaju sve Nat specifikacije trivijalno
- Nema indukcije → nema pravih formalnih dokaza
- Anti-hack mehanizmi se ne aktiviraju jer svi dokazi prolaze

## Files to Modify

### 1. `internal/ir/types.go`
- Dodati `StateType` enum sa podržanim tipovima
- Dodati validaciju state type-a
- Dodati nove ExprType za List operacije: `reverse`, `head`, `tail`, `nil`, `cons`

### 2. `internal/ir/codegen.go`
- `GenerateSpec()`: mapirati state string na Lean type
- `GenerateProof()`: adaptive tactic selection baziran na state type
- `exprToLean()`: dodati `reverse`, `head`, `tail`, `nil`, `cons`
- Dodati helper funkciju `tacticForStateType(stateType string) string`

### 3. `validation/Validation/SpecDSL.lean`
- Dodati `ListSpec` structure za List-based specifikacije
- Dodati proof obligations specifične za Liste:
  - `preservesLength`
  - `preservesElements`
- Dodati helper leme za indukciju:
  - `reverse_reverse`
  - `append_assoc`
  - `length_append`

### 4. `validation/Validation/ListLemmas.lean` (NEW)
- Kolekcija dokazanih lema za List operacije
- Import iz Mathlib ili ručni dokazi
- Ove leme se mogu koristiti kao hints

### 5. `experiment/specs/hard/` (NEW DIRECTORY)
- 10 teških specifikacija sa gradijentom težine:

```
hard/
├── 01_reverse_involutive.json    # reverse (reverse xs) = xs
├── 02_append_length.json          # length (xs ++ ys) = length xs + length ys
├── 03_append_assoc.json           # (xs ++ ys) ++ zs = xs ++ (ys ++ zs)
├── 04_reverse_append.json         # reverse (xs ++ ys) = reverse ys ++ reverse xs
├── 05_map_compose.json            # map f (map g xs) = map (f ∘ g) xs
├── 06_filter_filter.json          # filter p (filter q xs) = filter (p ∧ q) xs
├── 07_fold_map.json               # fold f init (map g xs) = fold (f ∘ g) init xs
├── 08_reverse_length.json         # length (reverse xs) = length xs
├── 09_pair_swap_involutive.json   # swap (swap p) = p
├── 10_gcd_commutative.json        # gcd a b = gcd b a
```

## Implementation Steps

### Phase 1: IR Extensions (2 files)

#### Step 1.1: Extend types.go
```go
// Supported state types
const (
    StateNat     = "Nat"
    StateListNat = "List Nat"
    StateNatPair = "Nat × Nat"
    StateBool    = "Bool"
)

// New expression types
const (
    ExprReverse ExprType = "reverse"  // List.reverse
    ExprHead    ExprType = "head"     // List.head
    ExprTail    ExprType = "tail"     // List.tail
    ExprNil     ExprType = "nil"      // []
    ExprCons    ExprType = "cons"     // x :: xs
    ExprFst     ExprType = "fst"      // Prod.fst
    ExprSnd     ExprType = "snd"      // Prod.snd
    ExprPair    ExprType = "pair"     // (a, b)
    ExprSwap    ExprType = "swap"     // Prod.swap
)

// ValidateStateType checks if state type is supported
func ValidateStateType(state string) error {
    switch state {
    case StateNat, StateListNat, StateNatPair, StateBool:
        return nil
    default:
        return fmt.Errorf("unsupported state type: %s", state)
    }
}
```

#### Step 1.2: Extend codegen.go

```go
// tacticForStateType returns appropriate tactics for the state type
func (g *LeanGenerator) tacticForStateType() string {
    switch g.doc.Spec.State {
    case "List Nat":
        return `  induction s with
  | nil => simp_all
  | cons h t ih => simp_all [ih]`
    case "Nat × Nat":
        return `  obtain ⟨a, b⟩ := s
  simp_all`
    default:
        return "  simp_all\n  omega"
    }
}

// Update GenerateProof to use adaptive tactics
func (g *LeanGenerator) GenerateProof() (string, error) {
    // ... existing code ...

    if g.doc.Proof.Auto {
        tactics := g.tacticForStateType()
        // Use tactics instead of hardcoded simp_all/omega
    }
}

// Add new expression handlers in exprToLean
case ExprReverse:
    inner, _ := e.AsUnary()
    i, _ := g.exprToLean(inner, stateVar)
    return fmt.Sprintf("(List.reverse %s)", i), nil

case ExprCons:
    left, right, _ := e.AsBinary()
    l, _ := g.exprToLean(left, stateVar)
    r, _ := g.exprToLean(right, stateVar)
    return fmt.Sprintf("(%s :: %s)", l, r), nil

case ExprNil:
    return "[]", nil

case ExprFst:
    inner, _ := e.AsUnary()
    i, _ := g.exprToLean(inner, stateVar)
    return fmt.Sprintf("(Prod.fst %s)", i), nil

case ExprSnd:
    inner, _ := e.AsUnary()
    i, _ := g.exprToLean(inner, stateVar)
    return fmt.Sprintf("(Prod.snd %s)", i), nil

case ExprPair:
    left, right, _ := e.AsBinary()
    l, _ := g.exprToLean(left, stateVar)
    r, _ := g.exprToLean(right, stateVar)
    return fmt.Sprintf("(%s, %s)", l, r), nil

case ExprSwap:
    inner, _ := e.AsUnary()
    i, _ := g.exprToLean(inner, stateVar)
    return fmt.Sprintf("(Prod.swap %s)", i), nil
```

### Phase 2: Lean Infrastructure (2 files)

#### Step 2.1: Create ListLemmas.lean
```lean
-- Helper lemmas for List-based specifications

theorem reverse_reverse (xs : List α) : xs.reverse.reverse = xs := by
  induction xs with
  | nil => rfl
  | cons h t ih => simp [List.reverse_cons, ih]

theorem append_length (xs ys : List α) :
  (xs ++ ys).length = xs.length + ys.length := by
  induction xs with
  | nil => simp
  | cons h t ih => simp [ih, Nat.add_assoc]

theorem append_assoc (xs ys zs : List α) :
  (xs ++ ys) ++ zs = xs ++ (ys ++ zs) := by
  induction xs with
  | nil => simp
  | cons h t ih => simp [ih]

-- ... more lemmas
```

#### Step 2.2: Extend SpecDSL.lean
```lean
-- List-specific proof obligations

def preservesLength (S : Spec) (c : Candidate S)
    [h : S.State = List Nat] : Prop :=
  ∀ s, S.inv s → (c.transform s).length = s.length

def preservesElements (S : Spec) (c : Candidate S)
    [h : S.State = List Nat] : Prop :=
  ∀ s x, S.inv s → x ∈ s → x ∈ (c.transform s)
```

### Phase 3: Create Hard Specifications (10 files)

#### Example: 01_reverse_involutive.json
```json
{
  "spec": {
    "name": "ReverseInvolutive",
    "state": "List Nat",
    "inv": { "true": true },
    "goal": { "eq": [
      { "reverse": { "reverse": { "var": "s" } } },
      { "var": "s" }
    ]},
    "step": { "eq": [
      { "var": "s'" },
      { "reverse": { "reverse": { "var": "s" } } }
    ]},
    "metric": { "len": { "var": "s" } }
  },
  "candidate": {
    "name": "ReverseInvolutiveStep",
    "transform": { "reverse": { "reverse": { "var": "s" } } }
  },
  "proof": {
    "name": "ReverseInvolutiveProof",
    "auto": true
  }
}
```

#### Example: 09_pair_swap_involutive.json
```json
{
  "spec": {
    "name": "SwapInvolutive",
    "state": "Nat × Nat",
    "inv": { "true": true },
    "goal": { "eq": [
      { "swap": { "swap": { "var": "s" } } },
      { "var": "s" }
    ]},
    "step": { "eq": [
      { "var": "s'" },
      { "swap": { "swap": { "var": "s" } } }
    ]},
    "metric": { "add": [{ "fst": { "var": "s" }}, { "snd": { "var": "s" }}] }
  },
  "candidate": {
    "name": "SwapInvolutiveStep",
    "transform": { "swap": { "swap": { "var": "s" } } }
  },
  "proof": {
    "name": "SwapInvolutiveProof",
    "auto": true
  }
}
```

### Phase 4: Integration & Testing

#### Step 4.1: Update codegen_test.go
```go
func TestGenerateListSpec(t *testing.T) {
    doc := &Document{
        Spec: Spec{
            Name:  "ReverseTest",
            State: "List Nat",
            // ...
        },
    }
    gen := NewLeanGenerator(doc)
    spec, err := gen.GenerateSpec()
    // Assert contains "State := List Nat"
    // Assert contains induction tactic
}
```

#### Step 4.2: Run validation
```bash
# Build Lean project
cd validation && lake build

# Run evolver with hard specs
go run ./cmd/evolver -specs experiment/specs/hard -generations 50 -pop-size 30
```

## Testing Plan

### Unit Tests
1. `codegen_test.go`: Test Lean generation for each new state type
2. `types_test.go`: Test state type validation

### Integration Tests
1. Run `lake build` on generated Lean code for each hard spec
2. Verify proofs compile (or fail appropriately for wrong candidates)

### Evolution Tests
1. Run evolver with hard specs
2. Verify:
   - Evolution runs >10 generations (not instant convergence)
   - Fitness distribution is varied (not all 1.0)
   - Anti-hack violations include `trivial_proofs` and `no_proof`
   - Proof complexity is higher (50+)

### Manual Verification
1. Inspect generated Lean code for correctness
2. Verify induction tactics are applied for List specs
3. Check proof complexity metrics

## Risks

### High Risk
1. **Lean 4 compatibility**: Induktivne taktike mogu zahtevati specifičnu sintaksu za Lean 4.27
   - Mitigation: Testirati svaku taktiku manualno pre kodiranja

2. **Mathlib dependency**: Neke List leme možda zahtevaju Mathlib
   - Mitigation: Koristiti samo stdlib leme ili napisati vlastite u ListLemmas.lean

### Medium Risk
3. **Auto-proof reliability**: Indukcija može zahtevati hint-ove koje ne možemo automatski generisati
   - Mitigation: Dodati `proof.hints` field u IR za custom taktike

4. **Performance**: Induktivni dokazi mogu biti spori
   - Mitigation: Postaviti razumne timeout-e (30s po proof-u)

### Low Risk
5. **Backward compatibility**: Postojeće Nat specs moraju nastaviti raditi
   - Mitigation: Default behavior ostaje `simp_all/omega` za Nat

## Success Criteria

- [ ] 10 hard specifikacija kompajliraju se u Lean
- [ ] Evolver radi >20 generacija bez instant konvergencije
- [ ] Prosečna proof complexity >50 (trenutno ~48)
- [ ] Anti-hack blokira >10% varijanti
- [ ] Fitness distribucija: min<0.5, max<1.0, avg~0.7

## Estimated Effort

| Phase | Files | Effort |
|-------|-------|--------|
| Phase 1: IR Extensions | 2 | 2-3 hours |
| Phase 2: Lean Infrastructure | 2 | 2-3 hours |
| Phase 3: Hard Specs | 10 | 1-2 hours |
| Phase 4: Testing | - | 1-2 hours |
| **Total** | **14** | **6-10 hours** |

## Dependencies

- Lean 4.27+ (already installed)
- No Mathlib required (using stdlib List lemmas)
- Go 1.21+ (existing requirement)
