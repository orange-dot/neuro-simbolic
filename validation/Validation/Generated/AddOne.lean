import Validation.SpecDSL

def AddOneSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s ≥ 10)
  step := fun s s' => (s' = (s + 1))
  metric := fun s => (10 - s)
