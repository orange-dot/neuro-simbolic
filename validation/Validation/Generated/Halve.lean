import Validation.SpecDSL

def HalveSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s' ≤ s)
  step := fun s s' => (s' = (s / 2))
  metric := fun s => s
