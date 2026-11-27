package marketing

import "testing"

// TestWorkerHasNoPureFunctions documents why this package has no table-driven
// unit tests: Worker only exposes Run/process/sendCampaign/sendSMSCampaign,
// all of which require a database transaction (repo.WithTenant) and external
// SMTP/SMS providers. Adding unit tests would require changing business code
// to inject those dependencies, which is out of scope here.
func TestWorkerHasNoPureFunctions(t *testing.T) {
	t.Log("marketing worker has no safely testable pure functions; no unit test added")
}
