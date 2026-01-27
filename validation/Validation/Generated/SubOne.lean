import Validation.SpecDSL

def SubOneSpec : Spec where
  State := Nat
  inv := fun s => (s > 0)
  goal := fun s => (s = 0)
  step := fun s s' => (s' = (s - 1))
  metric := fun s => s
