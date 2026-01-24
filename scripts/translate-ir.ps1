param(
  [Parameter(Mandatory = $true)]
  [string]$IrPath,
  [string]$OutDir = $null
)

$root = Resolve-Path (Join-Path $PSScriptRoot "..")
$project = Join-Path $root "validation"
if (-not $OutDir) {
  $OutDir = Join-Path $project "Validation\Generated"
}

if (-not (Test-Path $IrPath)) {
  throw "IR file not found: $IrPath"
}

function Format-Expr {
  param($expr)

  if ($null -eq $expr) { throw "Expression is null" }

  if ($expr -is [string]) { return $expr }
  if ($expr -is [int] -or $expr -is [long]) { return $expr.ToString() }

  $names = $expr.PSObject.Properties.Name

  if ($names -contains 'var') { return $expr.var }
  if ($names -contains 'nat') { return [string]$expr.nat }
  if ($names -contains 'add') {
    $a = Format-Expr $expr.add[0]
    $b = Format-Expr $expr.add[1]
    return "($a + $b)"
  }
  if ($names -contains 'pred') {
    $a = Format-Expr $expr.pred
    return "(Nat.pred $a)"
  }
  if ($names -contains 'succ') {
    $a = Format-Expr $expr.succ
    return "(Nat.succ $a)"
  }

  throw "Unsupported expression: $($expr | ConvertTo-Json -Compress)"
}

function Format-Pred {
  param($pred)

  if ($null -eq $pred) { throw "Predicate is null" }
  if ($pred -is [string]) { return $pred }

  $names = $pred.PSObject.Properties.Name

  if ($names -contains 'true') { return "True" }
  if ($names -contains 'eq') {
    $a = Format-Expr $pred.eq[0]
    $b = Format-Expr $pred.eq[1]
    return "($a = $b)"
  }
  if ($names -contains 'le') {
    $a = Format-Expr $pred.le[0]
    $b = Format-Expr $pred.le[1]
    return "($a <= $b)"
  }
  if ($names -contains 'and') {
    $parts = @()
    foreach ($p in $pred.and) { $parts += (Format-Pred $p) }
    return "(" + ($parts -join " /\\ ") + ")"
  }

  throw "Unsupported predicate: $($pred | ConvertTo-Json -Compress)"
}

function Is-Var {
  param($expr, [string]$name)
  if ($expr -is [string]) { return $expr -eq $name }
  $names = $expr.PSObject.Properties.Name
  return ($names -contains 'var' -and $expr.var -eq $name)
}

function Is-PredOfVar {
  param($expr, [string]$name)
  $names = $expr.PSObject.Properties.Name
  return ($names -contains 'pred' -and (Is-Var $expr.pred $name))
}

function Ast-Equals {
  param($a, $b)
  return (ConvertTo-Json $a -Compress) -eq (ConvertTo-Json $b -Compress)
}

$ir = Get-Content $IrPath -Raw | ConvertFrom-Json

if (-not $ir.spec -or -not $ir.candidate -or -not $ir.proof) {
  throw "IR must include spec, candidate, and proof fields."
}

New-Item -ItemType Directory -Force $OutDir | Out-Null

# Backward-compatible stub: spec/candidate/proof are strings
if ($ir.spec -is [string]) {
  $spec = $ir.spec
  $candidate = $ir.candidate
  $proof = $ir.proof

  $lean = @"
import Validation.Specs.$spec
import Validation.Candidates.$candidate
import Validation.Proofs.$proof
"@

  Set-Content (Join-Path $OutDir "Run.lean") $lean

  $info = [ordered]@{
    spec = $spec
    candidate = $candidate
    proof = $proof
    module = "Validation.Generated.Run"
  }

  $info | ConvertTo-Json -Depth 3
  exit 0
}

$specName = $ir.spec.name
$candidateName = $ir.candidate.name
$proofName = $ir.proof.name
$auto = $ir.proof.auto

if (-not $specName -or -not $candidateName -or -not $proofName) {
  throw "IR object must include spec.name, candidate.name, and proof.name"
}

if ($auto -ne $true) {
  throw "Only proof.auto=true is supported for now"
}

$stateType = $ir.spec.state
if (-not $stateType) { $stateType = "Nat" }

$inv = Format-Pred $ir.spec.inv
$goal = Format-Pred $ir.spec.goal
$step = Format-Pred $ir.spec.step
$metric = Format-Expr $ir.spec.metric
$transform = Format-Expr $ir.candidate.transform

$specPath = Join-Path $OutDir "$specName.lean"
$candidatePath = Join-Path $OutDir "$candidateName.lean"
$proofPath = Join-Path $OutDir "$proofName.lean"
$runPath = Join-Path $OutDir "Run.lean"

$specLean = @"
import Validation.SpecDSL

-- Generated from IR: $IrPath

def $specName : Spec where
  State  := $stateType
  inv    := fun s => $inv
  goal   := fun s => $goal
  step   := fun s s' => $step
  metric := fun s => $metric
"@

$candidateLean = @"
import Validation.SpecDSL
import Validation.Generated.$specName

-- Generated from IR: $IrPath

def $candidateName : Candidate $specName where
  transform := fun s => $transform
"@

$invIsTrue = ($ir.spec.inv.PSObject.Properties.Name -contains 'true')
$stepMatches = $false
if ($ir.spec.step.PSObject.Properties.Name -contains 'eq') {
  $lhs = $ir.spec.step.eq[0]
  $rhs = $ir.spec.step.eq[1]
  $stepMatches = (Is-Var $lhs "s'") -and (Ast-Equals $rhs $ir.candidate.transform)
}

$metricIsIdentity = Is-Var $ir.spec.metric "s"
$transformIsPred = Is-PredOfVar $ir.candidate.transform "s"
$metricIsConst = ($ir.spec.metric.PSObject.Properties.Name -contains 'nat')

if (-not $invIsTrue) {
  throw "Auto-proof requires inv = True"
}

if (-not $stepMatches) {
  throw "Auto-proof requires step to match candidate transform"
}

$proofBody = @"
import Validation.SpecDSL
import Validation.Generated.$specName
import Validation.Generated.$candidateName

-- Generated from IR: $IrPath

theorem preserves_inv : preservesInv $specName $candidateName := by
  intro s hs
  exact hs

theorem respects_step : respectsStep $specName $candidateName := by
  intro s hs
  rfl
"@

if ($metricIsIdentity -and $transformIsPred) {
  $proofBody += @"

-- Helper: pred is never greater than original

theorem pred_le (s : Nat) : Nat.pred s <= s := by
  cases s with
  | zero => simp
  | succ n => simp

-- Proof: metric is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
  exact pred_le s
"@
} elseif ($metricIsConst) {
  $proofBody += @"

-- Proof: constant metric is non-increasing

theorem metric_nonincreasing : metricNonincreasing $specName $candidateName := by
  intro s hs
  simp [$specName, $candidateName]
"@
} else {
  throw "Auto-proof requires metric = s with pred transform, or constant metric"
}

$runLean = @"
import Validation.Generated.$specName
import Validation.Generated.$candidateName
import Validation.Generated.$proofName
"@

Set-Content $specPath $specLean
Set-Content $candidatePath $candidateLean
Set-Content $proofPath $proofBody
Set-Content $runPath $runLean

$info = [ordered]@{
  spec = $specName
  candidate = $candidateName
  proof = $proofName
  module = "Validation.Generated.Run"
  generated = [ordered]@{
    spec_path = (Split-Path -Leaf $specPath)
    candidate_path = (Split-Path -Leaf $candidatePath)
    proof_path = (Split-Path -Leaf $proofPath)
    run_path = (Split-Path -Leaf $runPath)
  }
}

$info | ConvertTo-Json -Depth 4
