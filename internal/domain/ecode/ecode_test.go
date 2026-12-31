package ecode

import "testing"

func TestRegisteredReasonKeepsKindAndCode(t *testing.T) {
	err := New(Unauthenticated, "unauthorized")
	if err.Kind != Unauthenticated || err.Reason != "unauthorized" || err.Code != ErrCodeUnauthorized {
		t.Fatalf("registered reason: %+v", err)
	}
	if !IsKind(err, Unauthenticated) || KindOf(err) != Unauthenticated {
		t.Fatal("kind lookup")
	}
	status, text := ClientText(err, "zh")
	if status != 401 || text == "" || text == "unauthorized" {
		t.Fatalf("client text: %d %q", status, text)
	}
}

func TestUnknownReasonUsesKindDefault(t *testing.T) {
	err := New(InvalidArgument, "not_registered_yet")
	if err.Code != ErrCodeInvalidRequest || err.Reason != "not_registered_yet" {
		t.Fatalf("default: %+v", err)
	}
}

func TestMetaOfUnknownCodeUsesRegisteredInternalText(t *testing.T) {
	status, text := MetaOf(99999, "en", nil)
	if status != 500 || text != "Internal server error" {
		t.Fatalf("fallback: %d %q", status, text)
	}
}
