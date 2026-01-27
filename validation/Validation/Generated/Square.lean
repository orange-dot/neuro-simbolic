import Validation.SpecDSL

def SquareSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s ≥ 4)
  step := fun s s' => (s' = (s * s))
  metric := fun s => 1
