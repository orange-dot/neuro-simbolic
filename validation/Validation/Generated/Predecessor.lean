import Validation.SpecDSL

def PredecessorSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s = 0)
  step := fun s s' => (s' = (Nat.pred s))
  metric := fun s => s
