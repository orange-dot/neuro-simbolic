package ir

import (
	"encoding/json"
	"fmt"
	"strings"
)

// LeanGenerator generates Lean 4 code from IR.
type LeanGenerator struct {
	doc *Document
}

// NewLeanGenerator creates a new Lean code generator.
func NewLeanGenerator(doc *Document) *LeanGenerator {
	return &LeanGenerator{doc: doc}
}

// GenerateSpec generates the Lean spec definition.
func (g *LeanGenerator) GenerateSpec() (string, error) {
	var sb strings.Builder

	sb.WriteString("import Validation.SpecDSL\n\n")

	// Generate spec
	sb.WriteString(fmt.Sprintf("def %sSpec : Spec where\n", g.doc.Spec.Name))
	sb.WriteString(fmt.Sprintf("  State := %s\n", g.doc.Spec.State))

	// inv
	invLean, err := g.exprToLean(g.doc.Spec.Inv, "s")
	if err != nil {
		return "", fmt.Errorf("generating inv: %w", err)
	}
	sb.WriteString(fmt.Sprintf("  inv := fun s => %s\n", invLean))

	// goal
	goalLean, err := g.exprToLean(g.doc.Spec.Goal, "s")
	if err != nil {
		return "", fmt.Errorf("generating goal: %w", err)
	}
	sb.WriteString(fmt.Sprintf("  goal := fun s => %s\n", goalLean))

	// step
	stepLean, err := g.exprToLean(g.doc.Spec.Step, "s")
	if err != nil {
		return "", fmt.Errorf("generating step: %w", err)
	}
	sb.WriteString(fmt.Sprintf("  step := fun s s' => %s\n", stepLean))

	// metric
	metricLean, err := g.exprToLean(g.doc.Spec.Metric, "s")
	if err != nil {
		return "", fmt.Errorf("generating metric: %w", err)
	}
	sb.WriteString(fmt.Sprintf("  metric := fun s => %s\n", metricLean))

	return sb.String(), nil
}

// GenerateCandidate generates the Lean candidate definition.
func (g *LeanGenerator) GenerateCandidate() (string, error) {
	var sb strings.Builder

	sb.WriteString("import Validation.SpecDSL\n")
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n\n", g.doc.Spec.Name))
	specRef := fmt.Sprintf("Validation.Generated.%s.%sSpec", g.doc.Spec.Name, g.doc.Spec.Name)

	transformLean, err := g.exprToLean(g.doc.Candidate.Transform, "s")
	if err != nil {
		return "", fmt.Errorf("generating transform: %w", err)
	}

	sb.WriteString(fmt.Sprintf("def %s : Candidate %s where\n", g.doc.Candidate.Name, specRef))
	sb.WriteString(fmt.Sprintf("  transform := fun s => %s\n", transformLean))

	return sb.String(), nil
}

// GenerateProof generates the Lean proof module.
func (g *LeanGenerator) GenerateProof() (string, error) {
	var sb strings.Builder

	sb.WriteString("import Validation.SpecDSL\n")
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Spec.Name))
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Candidate.Name))

	// Import ListLemmas for List-based specs
	if IsInductiveStateType(g.doc.Spec.State) {
		sb.WriteString("import Validation.ListLemmas\n")
	}
	sb.WriteString("\n")

	specName := fmt.Sprintf("Validation.Generated.%s.%sSpec", g.doc.Spec.Name, g.doc.Spec.Name)
	candidateName := fmt.Sprintf("Validation.Generated.%s.%s", g.doc.Candidate.Name, g.doc.Candidate.Name)

	if g.doc.Proof.Auto {
		// Get adaptive tactics based on state type
		invTactics := g.tacticsForInv()
		stepTactics := g.tacticsForStep()
		metricTactics := g.tacticsForMetric()

		// Generate proofs for preservesInv, respectsStep, and metricNonincreasing
		sb.WriteString(fmt.Sprintf("theorem %s_preserves_inv : preservesInv %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  intro s hs\n")
		sb.WriteString(invTactics)
		sb.WriteString("\n\n")

		sb.WriteString(fmt.Sprintf("theorem %s_respects_step : respectsStep %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  intro s hs\n")
		sb.WriteString(stepTactics)
		sb.WriteString("\n\n")

		sb.WriteString(fmt.Sprintf("theorem %s_metric_nonincreasing : metricNonincreasing %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  intro s hs\n")
		sb.WriteString(metricTactics)
		sb.WriteString("\n")
	} else {
		sb.WriteString(fmt.Sprintf("-- Manual proof required for %s\n", g.doc.Proof.Name))
		sb.WriteString(fmt.Sprintf("theorem %s_preserves_inv : preservesInv %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  sorry\n\n")

		sb.WriteString(fmt.Sprintf("theorem %s_respects_step : respectsStep %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  sorry\n\n")

		sb.WriteString(fmt.Sprintf("theorem %s_metric_nonincreasing : metricNonincreasing %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  sorry\n")
	}

	return sb.String(), nil
}

// tacticsForInv returns tactics for preservesInv proof based on state type.
func (g *LeanGenerator) tacticsForInv() string {
	switch g.doc.Spec.State {
	case StateListNat:
		return `  induction s with
  | nil => simp_all
  | cons h t ih => simp_all [Candidate.transform, ih]`
	case StateNatPair:
		return `  obtain ⟨a, b⟩ := s
  simp_all [Candidate.transform]`
	default:
		return "  simp_all"
	}
}

// tacticsForStep returns tactics for respectsStep proof based on state type.
func (g *LeanGenerator) tacticsForStep() string {
	switch g.doc.Spec.State {
	case StateListNat:
		return `  induction s with
  | nil => simp_all [Candidate.transform]; rfl
  | cons h t ih => simp_all [Candidate.transform]; rfl`
	case StateNatPair:
		return `  obtain ⟨a, b⟩ := s
  simp_all [Candidate.transform]
  rfl`
	default:
		return `  simp_all [Candidate.transform]
  rfl`
	}
}

// tacticsForMetric returns tactics for metricNonincreasing proof based on state type.
func (g *LeanGenerator) tacticsForMetric() string {
	switch g.doc.Spec.State {
	case StateListNat:
		return `  induction s with
  | nil => simp_all [Candidate.transform]
  | cons h t ih =>
    simp_all [Candidate.transform]
    omega`
	case StateNatPair:
		return `  obtain ⟨a, b⟩ := s
  simp_all [Candidate.transform]
  omega`
	default:
		return `  simp_all [Candidate.transform]
  omega`
	}
}

// GenerateRun generates the Run.lean file for validation.
func (g *LeanGenerator) GenerateRun() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Spec.Name))
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Candidate.Name))
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%sProof\n\n", g.doc.Proof.Name))

	sb.WriteString(fmt.Sprintf("#check Validation.Generated.%sProof.%s_preserves_inv\n", g.doc.Proof.Name, g.doc.Proof.Name))
	sb.WriteString(fmt.Sprintf("#check Validation.Generated.%sProof.%s_respects_step\n", g.doc.Proof.Name, g.doc.Proof.Name))
	sb.WriteString(fmt.Sprintf("#check Validation.Generated.%sProof.%s_metric_nonincreasing\n", g.doc.Proof.Name, g.doc.Proof.Name))

	return sb.String()
}

// exprToLean converts an IR expression to Lean 4 syntax.
func (g *LeanGenerator) exprToLean(e Expr, stateVar string) (string, error) {
	typ, err := e.Type()
	if err != nil {
		return "", err
	}

	switch typ {
	case ExprVar:
		v, err := e.AsVar()
		if err != nil {
			return "", err
		}
		return v, nil

	case ExprNat:
		n, err := e.AsNat()
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%d", n), nil

	case ExprBool:
		b, err := e.AsBool()
		if err != nil {
			return "", err
		}
		if b {
			return "true", nil
		}
		return "false", nil

	case ExprTrue:
		return "True", nil

	case ExprFalse:
		return "False", nil

	case ExprAdd:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s + %s)", l, r), nil

	case ExprSub:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s - %s)", l, r), nil

	case ExprMul:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s * %s)", l, r), nil

	case ExprDiv:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s / %s)", l, r), nil

	case ExprMod:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s %% %s)", l, r), nil

	case ExprPow:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ^ %s)", l, r), nil

	case ExprPred:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(Nat.pred %s)", i), nil

	case ExprSucc:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(Nat.succ %s)", i), nil

	case ExprIf:
		cond, then, els, err := e.AsTernary()
		if err != nil {
			return "", err
		}
		c, err := g.exprToLean(cond, stateVar)
		if err != nil {
			return "", err
		}
		t, err := g.exprToLean(then, stateVar)
		if err != nil {
			return "", err
		}
		el, err := g.exprToLean(els, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(if %s then %s else %s)", c, t, el), nil

	case ExprEq:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s = %s)", l, r), nil

	case ExprNe:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ≠ %s)", l, r), nil

	case ExprLe:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ≤ %s)", l, r), nil

	case ExprLt:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s < %s)", l, r), nil

	case ExprGe:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ≥ %s)", l, r), nil

	case ExprGt:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s > %s)", l, r), nil

	case ExprAnd:
		exprs, err := e.AsVariadic()
		if err != nil {
			return "", err
		}
		parts := make([]string, len(exprs))
		for i, ex := range exprs {
			p, err := g.exprToLean(ex, stateVar)
			if err != nil {
				return "", err
			}
			parts[i] = p
		}
		return "(" + strings.Join(parts, " ∧ ") + ")", nil

	case ExprOr:
		exprs, err := e.AsVariadic()
		if err != nil {
			return "", err
		}
		parts := make([]string, len(exprs))
		for i, ex := range exprs {
			p, err := g.exprToLean(ex, stateVar)
			if err != nil {
				return "", err
			}
			parts[i] = p
		}
		return "(" + strings.Join(parts, " ∨ ") + ")", nil

	case ExprNot:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(¬%s)", i), nil

	// Temporal operators
	case ExprEventually:
		// eventually φ - uses the Eventually predicate from DSL
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(eventually (fun %s => %s))", stateVar, i), nil

	case ExprAlways:
		// always φ - uses the Always predicate from DSL
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(always (fun %s => %s))", stateVar, i), nil

	case ExprUntil:
		// φ until ψ
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(until (fun %s => %s) (fun %s => %s))", stateVar, l, stateVar, r), nil

	// Bounded quantifiers
	case ExprForallBounded:
		// forall_bounded: {"forall_bounded": {"var": "x", "lower": expr, "upper": expr, "body": expr}}
		return g.boundedQuantifier(e, "forall", stateVar)

	case ExprExistsBounded:
		// exists_bounded: {"exists_bounded": {"var": "x", "lower": expr, "upper": expr, "body": expr}}
		return g.boundedQuantifier(e, "exists", stateVar)

	// List operations
	case ExprList:
		exprs, err := e.AsVariadic()
		if err != nil {
			return "", err
		}
		parts := make([]string, len(exprs))
		for i, ex := range exprs {
			p, err := g.exprToLean(ex, stateVar)
			if err != nil {
				return "", err
			}
			parts[i] = p
		}
		return "[" + strings.Join(parts, ", ") + "]", nil

	case ExprRange:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(List.range' %s (%s - %s + 1))", l, r, l), nil

	case ExprIn:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ∈ %s)", l, r), nil

	case ExprLen:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(List.length %s)", i), nil

	case ExprIndex:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s[%s]!)", l, r), nil

	case ExprConcat:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s ++ %s)", l, r), nil

	case ExprReverse:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(List.reverse %s)", i), nil

	case ExprHead:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(List.headD %s 0)", i), nil

	case ExprTail:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(List.tail %s)", i), nil

	case ExprNil:
		return "[]", nil

	case ExprCons:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s :: %s)", l, r), nil

	case ExprFst:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(Prod.fst %s)", i), nil

	case ExprSnd:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(Prod.snd %s)", i), nil

	case ExprPair:
		left, right, err := e.AsBinary()
		if err != nil {
			return "", err
		}
		l, err := g.exprToLean(left, stateVar)
		if err != nil {
			return "", err
		}
		r, err := g.exprToLean(right, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(%s, %s)", l, r), nil

	case ExprSwap:
		inner, err := e.AsUnary()
		if err != nil {
			return "", err
		}
		i, err := g.exprToLean(inner, stateVar)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("(Prod.swap %s)", i), nil

	case ExprMap:
		// map: {"map": {"fn": expr, "list": expr}}
		return g.higherOrderOp(e, "List.map", stateVar)

	case ExprFilter:
		// filter: {"filter": {"fn": expr, "list": expr}}
		return g.higherOrderOp(e, "List.filter", stateVar)

	case ExprFold:
		// fold: {"fold": {"fn": expr, "init": expr, "list": expr}}
		return g.foldOp(e, stateVar)

	case ExprHint:
		// hint annotations are ignored in code generation but preserved in IR
		inner, err := e.AsUnary()
		if err != nil {
			// If hint has no body, return True
			return "True", nil
		}
		return g.exprToLean(inner, stateVar)

	default:
		return "", fmt.Errorf("unsupported expression type: %s", typ)
	}
}

// boundedQuantifier handles forall_bounded and exists_bounded expressions.
func (g *LeanGenerator) boundedQuantifier(e Expr, quantifier string, stateVar string) (string, error) {
	// Extract the quantifier structure: {"forall_bounded": {"var": "x", "lower": ..., "upper": ..., "body": ...}}
	raw := e.Raw()
	var m map[string]map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("parsing bounded quantifier: %w", err)
	}

	var inner map[string]interface{}
	for _, v := range m {
		inner = v
		break
	}

	varName, _ := inner["var"].(string)
	if varName == "" {
		varName = "x"
	}

	lowerJSON, _ := json.Marshal(inner["lower"])
	upperJSON, _ := json.Marshal(inner["upper"])
	bodyJSON, _ := json.Marshal(inner["body"])

	lowerExpr := Expr{raw: lowerJSON}
	upperExpr := Expr{raw: upperJSON}
	bodyExpr := Expr{raw: bodyJSON}

	lower, err := g.exprToLean(lowerExpr, stateVar)
	if err != nil {
		return "", err
	}
	upper, err := g.exprToLean(upperExpr, stateVar)
	if err != nil {
		return "", err
	}
	body, err := g.exprToLean(bodyExpr, stateVar)
	if err != nil {
		return "", err
	}

	if quantifier == "forall" {
		return fmt.Sprintf("(∀ %s, %s ≤ %s → %s ≤ %s → %s)", varName, lower, varName, varName, upper, body), nil
	}
	return fmt.Sprintf("(∃ %s, %s ≤ %s ∧ %s ≤ %s ∧ %s)", varName, lower, varName, varName, upper, body), nil
}

// higherOrderOp handles map and filter expressions.
func (g *LeanGenerator) higherOrderOp(e Expr, op string, stateVar string) (string, error) {
	raw := e.Raw()
	var m map[string]map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("parsing higher-order op: %w", err)
	}

	var inner map[string]interface{}
	for _, v := range m {
		inner = v
		break
	}

	fnJSON, _ := json.Marshal(inner["fn"])
	listJSON, _ := json.Marshal(inner["list"])

	fnExpr := Expr{raw: fnJSON}
	listExpr := Expr{raw: listJSON}

	fn, err := g.exprToLean(fnExpr, stateVar)
	if err != nil {
		return "", err
	}
	list, err := g.exprToLean(listExpr, stateVar)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("(%s %s %s)", op, fn, list), nil
}

// foldOp handles fold expressions.
func (g *LeanGenerator) foldOp(e Expr, stateVar string) (string, error) {
	raw := e.Raw()
	var m map[string]map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return "", fmt.Errorf("parsing fold op: %w", err)
	}

	var inner map[string]interface{}
	for _, v := range m {
		inner = v
		break
	}

	fnJSON, _ := json.Marshal(inner["fn"])
	initJSON, _ := json.Marshal(inner["init"])
	listJSON, _ := json.Marshal(inner["list"])

	fnExpr := Expr{raw: fnJSON}
	initExpr := Expr{raw: initJSON}
	listExpr := Expr{raw: listJSON}

	fn, err := g.exprToLean(fnExpr, stateVar)
	if err != nil {
		return "", err
	}
	init, err := g.exprToLean(initExpr, stateVar)
	if err != nil {
		return "", err
	}
	list, err := g.exprToLean(listExpr, stateVar)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("(List.foldl %s %s %s)", fn, init, list), nil
}
