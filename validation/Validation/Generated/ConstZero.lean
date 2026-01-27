import Validation.SpecDSL

def ConstZeroSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s = 0)
  step := fun s s' => (s' = 0)
  metric := fun s => s
