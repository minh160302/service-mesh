package models

import "testing"

func TestOTelLogRecord_BasicInit(t *testing.T) {
	r := OTelLogRecord{ServiceName: "svc", Body: "msg"}
	if r.ServiceName != "svc" || r.Body != "msg" {
		t.Fatalf("unexpected values: %+v", r)
	}
}
