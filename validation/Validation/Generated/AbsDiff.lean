import Validation.SpecDSL

def AbsDiffSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s = 0)
  step := fun s s' => (s' = (if (s > 5) then (s - 5) else (5 - s)))
  metric := fun s => s
