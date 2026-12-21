package auth

import "testing"

// Real token emitted by Qoder 0.6.11's runtime-info helper; derived fields are
// from the same helper run. This guards the pure-Go XXH64/mark derivation.
func TestDeriveUMIDCodesMatchesOfficialHelper(t *testing.T) {
	const token = "P1gA3ZlcOR8HqRFxFwHhRRzTX3HV_Kh39UfXgtI0W2wGc5bFukpifQQv7AYnnFvw0T0wNUao-QerzTWnqaJbyfqU"
	got := deriveUMIDCodes(token, 91, 0)
	const wantType = "e09010b691f43921cc"
	const wantCode = "0f7a6c03000dc8f753"
	if got.MachineType != wantType || got.MachineCode != wantCode {
		t.Fatalf("deriveUMIDCodes = %+v, want type=%s code=%s", got, wantType, wantCode)
	}
}
