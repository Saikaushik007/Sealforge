# admission.rego — Phase 4 stub
#
# This file will contain the OPA Rego policy that gates deployments.
# Rules to implement (per 02_PRD.md §4.4):
#   1. attestation_exists   — build must have a signed attestation in the DB
#   2. signature_valid      — cosign must be able to verify the signature against Rekor
#   3. builder_identity     — builder identity must match the expected GitHub Actions runner
#   4. artifact_hash_match  — artifact hash in attestation must match the actual artifact
#
# Fail-closed: if any check is missing or ambiguous, default is DENY.

package secureci.admission

# Placeholder — will be replaced in Phase 4 with real rules.
default allow = false
