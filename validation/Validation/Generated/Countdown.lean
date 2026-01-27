import Validation.SpecDSL

def CountdownSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s = 0)
  step := fun s s' => (s' = (Nat.pred s))
  metric := fun s => s
