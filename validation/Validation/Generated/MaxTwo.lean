import Validation.SpecDSL

def MaxTwoSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s ≥ 5)
  step := fun s s' => (s' = (if (s ≥ 5) then s else 5))
  metric := fun s => 1
