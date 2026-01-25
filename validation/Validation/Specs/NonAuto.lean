import Validation.SpecDSL

-- Non-auto spec (intentionally hard)

def NonAutoSpec : Spec where
  State  := Nat
  inv    := fun s => s <= 10
  goal   := fun s => s = 0
  step   := fun s s' => s' = s % 2
  metric := fun s => Nat.pow s 2
