-- Embedded DSL for specs and candidates (Lean 4)

structure Spec where
  State  : Type
  inv    : State -> Prop
  goal   : State -> Prop
  step   : State -> State -> Prop
  metric : State -> Nat

structure Candidate (S : Spec) where
  transform : S.State -> S.State

def preservesInv (S : Spec) (c : Candidate S) : Prop :=
  forall s, S.inv s -> S.inv (c.transform s)

def respectsStep (S : Spec) (c : Candidate S) : Prop :=
  forall s, S.inv s -> S.step s (c.transform s)

def metricNonincreasing (S : Spec) (c : Candidate S) : Prop :=
  forall s, S.inv s -> S.metric (c.transform s) <= S.metric s

def metricDecreasesUnlessGoal (S : Spec) (c : Candidate S) : Prop :=
  forall s, S.inv s -> (S.goal s \/ S.metric (c.transform s) < S.metric s)
