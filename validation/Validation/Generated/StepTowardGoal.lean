import Validation.SpecDSL
import Validation.Generated.Arithmetic

def StepTowardGoal : Candidate Validation.Generated.Arithmetic.ArithmeticSpec where
  transform := fun s => (Nat.pred s)
