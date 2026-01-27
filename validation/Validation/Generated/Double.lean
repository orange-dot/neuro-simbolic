import Validation.SpecDSL

def DoubleSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s ≥ 10)
  step := fun s s' => (s' = (s * 2))
  metric := fun s => (10 - s)
