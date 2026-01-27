import Validation.SpecDSL

def DivTwoSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s ≤ 1)
  step := fun s s' => (s' = (s / 2))
  metric := fun s => s
