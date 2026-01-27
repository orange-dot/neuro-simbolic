import Validation.SpecDSL

def IncrementSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s = 10)
  step := fun s s' => (s' = (Nat.succ s))
  metric := fun s => (10 - s)
