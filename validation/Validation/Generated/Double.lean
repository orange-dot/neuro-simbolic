import Validation.SpecDSL

def DoubleSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s' = (2 * s))
  step := fun s s' => (s' = (s + s))
  metric := fun s => s
