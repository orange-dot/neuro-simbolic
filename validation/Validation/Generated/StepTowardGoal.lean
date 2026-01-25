import Validation.SpecDSL
import Validation.Generated.Arithmetic

namespace Generated

def StepTowardGoal : Candidate ArithmeticSpec where
  transform := fun s => (s - 1)

end Generated
