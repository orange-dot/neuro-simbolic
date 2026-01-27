import Validation.SpecDSL
import Validation.Specs.Arithmetic
import Validation.Candidates.StepTowardGoal

-- Proof: invariant preservation

theorem step_preserves_inv : preservesInv ArithmeticSpec StepTowardGoal := by
  intro s hs
  exact hs

-- Proof: respects transition relation

theorem step_respects_step : respectsStep ArithmeticSpec StepTowardGoal := by
  intro s hs
  rfl

-- Helper: pred is never greater than original

theorem pred_le (s : Nat) : Nat.pred s <= s := by
  cases s with
  | zero => simp
  | succ n => simp

-- Proof: distance-to-goal metric is non-increasing

theorem step_metric_nonincreasing :
  metricNonincreasing ArithmeticSpec StepTowardGoal := by
  intro s hs
  simp [ArithmeticSpec, StepTowardGoal, distanceToGoal, stepTowardGoal]
  exact pred_le s

-- Proof: metric strictly decreases unless already at the goal

theorem step_metric_decreases_unless_goal :
  metricDecreasesUnlessGoal ArithmeticSpec StepTowardGoal := by
  intro s hs
  cases s with
  | zero =>
      left
      simp [ArithmeticSpec]
  | succ n =>
      right
      have h : n < Nat.succ n := Nat.lt_succ_self n
      simpa [ArithmeticSpec, StepTowardGoal, distanceToGoal, stepTowardGoal] using h

-- Proof: goal reached from a specific initial state (1)

theorem step_reaches_goal_from_one :
  ArithmeticSpec.goal (StepTowardGoal.transform 1) := by
  simp [ArithmeticSpec, StepTowardGoal, stepTowardGoal]
