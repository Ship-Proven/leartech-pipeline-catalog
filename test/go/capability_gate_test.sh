#!/bin/sh
# capability_gate_test.sh — the CAPABILITIES gate is GONE, and the honest backstops it hid behind
# are still there.
#
# WHAT IT WAS, AND WHY IT WENT. A cluster stated what it could run in `CAPABILITIES`
# (sp-cluster-profile), and a step whose capability was absent printed
# `skipped: <what> — <why>` and exited 0. It was added (2026-12-22) because a customer cluster
# had none of the build cluster's estate — no JX preview world, no ai-review gateway key, no
# preview URL to scan — and those steps FAILED for a reason that was not the code's.
#
# TWO THINGS CHANGED SINCE, and both are why it is now the wrong answer:
#
#   1. the preview is no longer a build-cluster capability. The catalog's own `sppreview`
#      deploys a preview on EVERY cluster (tasks/go and tasks/angular, 2026-12-28), so a
#      `skipped: end2end — this cluster has no preview world` is simply FALSE on a customer.
#   2. `exit 0` is a GREEN TICK for a check that did not run. The capability declaration is a
#      second, weaker copy of a fact the task can just check: is there a gateway key? is the
#      preview namespace there? Leaving it in place turns "this cluster cannot run the suite"
#      into a passing check, which is the one verdict a gate must never give.
#
# So the capability list is decommissioned and each former-gated step fails — or says it
# cannot run — on the FACT it actually needs:
#
#   ai-review      no gateway key       -> `skipped: ai-review — the gateway key is empty`
#   dynamic-scan   preview never ready  -> the `preview namespace not ready` notice, posting to the PR
#   end2end        nothing to gate on   -> runs; if the preview is not there the await phase says so
#
# THIS TEST IS THE RATCHET IN BOTH DIRECTIONS: a task that starts reading CAPABILITIES again
# fails here (the gate must not come back), and a task that loses its real backstop fails too.
set -eu
cd "$(dirname "$0")/../.."

fail=0
bad() { echo "FAIL: $*"; fail=1; }
ok()  { echo "  ok   $*"; }

echo "== the capability gate is decommissioned: no task reads CAPABILITIES =="
hits=$(grep -rln 'CAPABILITIES' tasks/ || true)
if [ -n "$hits" ]; then
  bad "these tasks still gate on CAPABILITIES: $hits"
else
  ok "no task reads CAPABILITIES"
fi

# The env declaration is as much the gate as the case-statement: a keyRef to a ConfigMap key
# that no longer exists is an empty variable and a gate that silently passes.
if grep -rn "key: CAPABILITIES" tasks/ >/dev/null 2>&1; then
  bad "a task still keyRefs CAPABILITIES"
else
  ok "no task keyRefs CAPABILITIES"
fi

echo "== and no step reports success for a capability it does not have =="
# A `skipped:` line that blames the CLUSTER ("this cluster has no ...") is the gate's own
# wording: it says the cluster chose not to, which is what made an unrunnable check look green.
if grep -rn "echo 'skipped:.*cluster has no" tasks/ --include='*.yaml' >/dev/null 2>&1; then
  bad "a task still skips by blaming the cluster: $(grep -rn "echo 'skipped:.*cluster has no" tasks/ --include='*.yaml' | head -1)"
else
  ok "no task skips by blaming the cluster"
fi

echo "== the honest backstop each former-gated step relies on is still there =="
# ai-review: no gateway key is the fact, and it says so.
if grep -q 'AI_GATEWAY_API_KEY' tasks/ai-review/pullrequest.yaml &&
   grep -q 'skipped: ai-review — the gateway key is empty' tasks/ai-review/pullrequest.yaml; then
  ok "ai-review skips on the empty gateway key"
else
  bad "ai-review lost its empty-gateway-key skip: a cluster with no key would now fail on a fact about itself"
fi
# dynamic-scan: the preview namespace is the fact; a preview that never arrives posts a notice.
if grep -q 'Preview namespace not created after' tasks/security-scan/dynamic/pullrequest.yaml; then
  ok "dynamic-scan reports a preview that never became ready"
else
  bad "dynamic-scan lost the preview-never-ready path: a cluster without a preview would scan nothing and pass"
fi
# end2end: no skip branch. Its verdict is the suite's, and the preview's absence is the await phase's finding.
if grep -q 'skipped: end2end' tasks/end2end/pullrequest.yaml; then
  bad "end2end has a skip branch again — a suite that did not run must not report success"
else
  ok "end2end has no skip branch; its verdict is the suite's"
fi

if [ "$fail" -ne 0 ]; then
  echo
  echo "The capability gate is decommissioned. A step that cannot run must say so from the fact"
  echo "it is missing (no key, no preview), not from a cluster-declared list — and never exit 0"
  echo "as though the check had passed."
fi
exit "$fail"
