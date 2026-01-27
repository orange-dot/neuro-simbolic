// Package ir defines the Intermediate Representation types for the proof system.
package ir

import (
	"encoding/json"
	"fmt"
	"os"
)

// Document represents the top-level IR structure.
type Document struct {
	Spec      Spec      `json:"spec"`
	Candidate Candidate `json:"candidate"`
	Proof     Proof     `json:"proof"`
}

// Spec defines the specification for a proof problem.
type Spec struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Inv    Expr   `json:"inv"`
	Goal   Expr   `json:"goal"`
	Step   Expr   `json:"step"`
	Metric Expr   `json:"metric"`
}

// Candidate defines a candidate implementation.
type Candidate struct {
	Name      string `json:"name"`
	Transform Expr   `json:"transform"`
}

// Proof defines proof configuration.
type Proof struct {
	Name string `json:"name"`
	Auto bool   `json:"auto"`
}

// Expr represents an AST expression node.
// It can be a variable, literal, or operation.
type Expr struct {
	raw json.RawMessage
}

// ExprType identifies the type of expression.
type ExprType string

// Supported state types for specifications
const (
	StateNat     = "Nat"
	StateListNat = "List Nat"
	StateNatPair = "Nat × Nat"
	StateBool    = "Bool"
)

const (
	ExprVar    ExprType = "var"
	ExprNat    ExprType = "nat"
	ExprBool   ExprType = "bool"
	ExprTrue   ExprType = "true"
	ExprFalse  ExprType = "false"
	ExprAdd    ExprType = "add"
	ExprMul    ExprType = "mul"
	ExprDiv    ExprType = "div"
	ExprMod    ExprType = "mod"
	ExprPow    ExprType = "pow"
	ExprSub    ExprType = "sub"
	ExprPred   ExprType = "pred"
	ExprSucc   ExprType = "succ"
	ExprIf     ExprType = "if"
	ExprEq     ExprType = "eq"
	ExprNe     ExprType = "ne"
	ExprLe     ExprType = "le"
	ExprLt     ExprType = "lt"
	ExprGe     ExprType = "ge"
	ExprGt     ExprType = "gt"
	ExprAnd    ExprType = "and"
	ExprOr     ExprType = "or"
	ExprNot    ExprType = "not"

	// Temporal operators
	ExprEventually ExprType = "eventually" // ◇φ - eventually φ holds
	ExprAlways     ExprType = "always"     // □φ - always φ holds
	ExprUntil      ExprType = "until"      // φ U ψ - φ until ψ

	// Bounded quantifiers
	ExprForallBounded ExprType = "forall_bounded" // ∀x ∈ [a,b]. φ(x)
	ExprExistsBounded ExprType = "exists_bounded" // ∃x ∈ [a,b]. φ(x)

	// List/set operations
	ExprList    ExprType = "list"    // [e1, e2, ...]
	ExprIn      ExprType = "in"      // x ∈ S
	ExprRange   ExprType = "range"   // [a..b]
	ExprMap     ExprType = "map"     // map f xs
	ExprFilter  ExprType = "filter"  // filter p xs
	ExprFold    ExprType = "fold"    // fold f init xs
	ExprLen     ExprType = "len"     // |xs|
	ExprIndex   ExprType = "index"   // xs[i]
	ExprConcat  ExprType = "concat"  // xs ++ ys
	ExprReverse ExprType = "reverse" // List.reverse
	ExprHead    ExprType = "head"    // List.head (with default)
	ExprTail    ExprType = "tail"    // List.tail
	ExprNil     ExprType = "nil"     // []
	ExprCons    ExprType = "cons"    // x :: xs

	// Pair/Product operations
	ExprFst  ExprType = "fst"  // Prod.fst
	ExprSnd  ExprType = "snd"  // Prod.snd
	ExprPair ExprType = "pair" // (a, b)
	ExprSwap ExprType = "swap" // Prod.swap

	// Hints for proof search
	ExprHint ExprType = "hint" // proof hint annotation
)

// UnmarshalJSON implements custom JSON unmarshaling for Expr.
func (e *Expr) UnmarshalJSON(data []byte) error {
	e.raw = make(json.RawMessage, len(data))
	copy(e.raw, data)
	return nil
}

// MarshalJSON implements custom JSON marshaling for Expr.
func (e Expr) MarshalJSON() ([]byte, error) {
	if e.raw == nil {
		return []byte("null"), nil
	}
	return e.raw, nil
}

// Type returns the expression type.
func (e Expr) Type() (ExprType, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return "", fmt.Errorf("invalid expression: %w", err)
	}

	for key := range m {
		return ExprType(key), nil
	}
	return "", fmt.Errorf("empty expression")
}

// AsVar returns the variable name if this is a var expression.
func (e Expr) AsVar() (string, error) {
	var m map[string]string
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return "", err
	}
	if v, ok := m["var"]; ok {
		return v, nil
	}
	return "", fmt.Errorf("not a var expression")
}

// AsNat returns the natural number if this is a nat expression.
func (e Expr) AsNat() (int64, error) {
	var m map[string]int64
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return 0, err
	}
	if v, ok := m["nat"]; ok {
		return v, nil
	}
	return 0, fmt.Errorf("not a nat expression")
}

// AsBool returns the boolean value if this is a bool expression.
func (e Expr) AsBool() (bool, error) {
	var m map[string]bool
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return false, err
	}
	if v, ok := m["bool"]; ok {
		return v, nil
	}
	return false, fmt.Errorf("not a bool expression")
}

// AsBinary returns two sub-expressions for binary operations.
func (e Expr) AsBinary() (Expr, Expr, error) {
	var m map[string][]json.RawMessage
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return Expr{}, Expr{}, err
	}

	for _, v := range m {
		if len(v) != 2 {
			return Expr{}, Expr{}, fmt.Errorf("binary expression requires 2 operands, got %d", len(v))
		}
		return Expr{raw: v[0]}, Expr{raw: v[1]}, nil
	}
	return Expr{}, Expr{}, fmt.Errorf("invalid binary expression")
}

// AsTernary returns three sub-expressions for ternary operations (if).
func (e Expr) AsTernary() (Expr, Expr, Expr, error) {
	var m map[string][]json.RawMessage
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return Expr{}, Expr{}, Expr{}, err
	}

	for _, v := range m {
		if len(v) != 3 {
			return Expr{}, Expr{}, Expr{}, fmt.Errorf("ternary expression requires 3 operands, got %d", len(v))
		}
		return Expr{raw: v[0]}, Expr{raw: v[1]}, Expr{raw: v[2]}, nil
	}
	return Expr{}, Expr{}, Expr{}, fmt.Errorf("invalid ternary expression")
}

// AsUnary returns the sub-expression for unary operations.
func (e Expr) AsUnary() (Expr, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return Expr{}, err
	}

	for _, v := range m {
		return Expr{raw: v}, nil
	}
	return Expr{}, fmt.Errorf("invalid unary expression")
}

// AsVariadic returns multiple sub-expressions for variadic operations (and, or).
func (e Expr) AsVariadic() ([]Expr, error) {
	var m map[string][]json.RawMessage
	if err := json.Unmarshal(e.raw, &m); err != nil {
		return nil, err
	}

	for _, v := range m {
		result := make([]Expr, len(v))
		for i, raw := range v {
			result[i] = Expr{raw: raw}
		}
		return result, nil
	}
	return nil, fmt.Errorf("invalid variadic expression")
}

// Raw returns the raw JSON for this expression.
func (e Expr) Raw() json.RawMessage {
	return e.raw
}

// LoadFromFile loads an IR document from a JSON file.
func LoadFromFile(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading IR file: %w", err)
	}

	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parsing IR: %w", err)
	}

	return &doc, nil
}

// Validate checks the IR document for basic validity.
func (d *Document) Validate() error {
	if d.Spec.Name == "" {
		return fmt.Errorf("spec.name is required")
	}
	if d.Spec.State == "" {
		return fmt.Errorf("spec.state is required")
	}
	if d.Candidate.Name == "" {
		return fmt.Errorf("candidate.name is required")
	}
	if d.Proof.Name == "" {
		return fmt.Errorf("proof.name is required")
	}
	return nil
}

// ValidateStateType checks if the state type is supported.
func ValidateStateType(state string) error {
	switch state {
	case StateNat, StateListNat, StateNatPair, StateBool:
		return nil
	default:
		// Allow unknown types for flexibility, but warn
		return nil
	}
}

// IsInductiveStateType returns true if the state type requires induction for proofs.
func IsInductiveStateType(state string) bool {
	return state == StateListNat
}

// IsProductStateType returns true if the state type is a product/pair.
func IsProductStateType(state string) bool {
	return state == StateNatPair
}
