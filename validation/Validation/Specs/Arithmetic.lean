import Validation.SpecDSL

-- Toy arithmetic spec (distance-to-goal metric)

def distanceToGoal (s : Nat) : Nat := s

def stepTowardGoal (s : Nat) : Nat := Nat.pred s

def ArithmeticSpec : Spec where
  State  := Nat
  inv    := fun _ => True
  goal   := fun s => s = 0
  step   := fun s s' => s' = stepTowardGoal s
  metric := distanceToGoal
