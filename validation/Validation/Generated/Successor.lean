import Validation.SpecDSL

def SuccessorSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s > 0)
  step := fun s s' => (s' = (Nat.succ s))
  metric := fun s => 1
