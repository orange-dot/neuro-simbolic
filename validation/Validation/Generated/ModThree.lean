import Validation.SpecDSL

def ModThreeSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s < 3)
  step := fun s s' => (s' = (s % 3))
  metric := fun s => s
