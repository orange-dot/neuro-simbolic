import Validation.SpecDSL

def TimesTwoSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s ≥ 16)
  step := fun s s' => (s' = (s * 2))
  metric := fun s => (16 - s)
