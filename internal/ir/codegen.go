package ir

import (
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
	sb.WriteString("namespace Generated\n\n")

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

	sb.WriteString("\nend Generated\n")

	return sb.String(), nil
}

// GenerateCandidate generates the Lean candidate definition.
func (g *LeanGenerator) GenerateCandidate() (string, error) {
	var sb strings.Builder

	sb.WriteString("import Validation.SpecDSL\n")
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n\n", g.doc.Spec.Name))
	sb.WriteString("namespace Generated\n\n")

	transformLean, err := g.exprToLean(g.doc.Candidate.Transform, "s")
	if err != nil {
		return "", fmt.Errorf("generating transform: %w", err)
	}

	sb.WriteString(fmt.Sprintf("def %s : Candidate %sSpec where\n", g.doc.Candidate.Name, g.doc.Spec.Name))
	sb.WriteString(fmt.Sprintf("  transform := fun s => %s\n", transformLean))

	sb.WriteString("\nend Generated\n")

	return sb.String(), nil
}

// GenerateProof generates the Lean proof module.
func (g *LeanGenerator) GenerateProof() (string, error) {
	var sb strings.Builder

	sb.WriteString("import Validation.SpecDSL\n")
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Spec.Name))
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n\n", g.doc.Candidate.Name))
	sb.WriteString("namespace Generated\n\n")

	specName := g.doc.Spec.Name + "Spec"
	candidateName := g.doc.Candidate.Name

	if g.doc.Proof.Auto {
		// Generate proofs for preservesInv, respectsStep, and metricNonincreasing
		sb.WriteString(fmt.Sprintf("theorem %s_preserves_inv : preservesInv %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  intro s hs\n")
		sb.WriteString("  simp_all\n\n")

		sb.WriteString(fmt.Sprintf("theorem %s_respects_step : respectsStep %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  intro s hs\n")
		sb.WriteString("  simp_all [Candidate.transform]\n")
		sb.WriteString("  rfl\n\n")

		sb.WriteString(fmt.Sprintf("theorem %s_metric_nonincreasing : metricNonincreasing %s %s := by\n",
			g.doc.Proof.Name, specName, candidateName))
		sb.WriteString("  intro s hs\n")
		sb.WriteString("  simp_all [Candidate.transform]\n")
		sb.WriteString("  omega\n")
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

	sb.WriteString("\nend Generated\n")

	return sb.String(), nil
}

// GenerateRun generates the Run.lean file for validation.
func (g *LeanGenerator) GenerateRun() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Spec.Name))
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%s\n", g.doc.Candidate.Name))
	sb.WriteString(fmt.Sprintf("import Validation.Generated.%sProof\n\n", g.doc.Proof.Name))

	sb.WriteString(fmt.Sprintf("#check Generated.%s_preserves_inv\n", g.doc.Proof.Name))
	sb.WriteString(fmt.Sprintf("#check Generated.%s_respects_step\n", g.doc.Proof.Name))
	sb.WriteString(fmt.Sprintf("#check Generated.%s_metric_nonincreasing\n", g.doc.Proof.Name))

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

	default:
		return "", fmt.Errorf("unsupported expression type: %s", typ)
	}
}
