import Validation.SpecDSL

def IsPositiveSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s > 0)
  step := fun s s' => (s' = s)
  metric := fun s => 0
