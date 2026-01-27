import Validation.SpecDSL

def IdentitySpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (s = s)
  step := fun s s' => (s' = s)
  metric := fun s => 0
