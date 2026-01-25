import Validation.SpecDSL

namespace Generated

def ArithmeticSpec : Spec where
  State := Nat
  inv := fun s => True
  goal := fun s => (if (s ≤ 1) then True else (s > 1))
  step := fun s s' => (s' = (s - 1))
  metric := fun s => 0

end Generated
