package entity

import "testing"

func TestTextArrayRoundTrip(t *testing.T) {
	samples := []TextArray{
		{},
		{"openid"},
		{"a", "b"},
		{"", "quote\"", "back\\slash", "a,b", "中文", "emoji🙂"},
	}
	for _, in := range samples {
		v, err := in.Value()
		if err != nil {
			t.Fatal(err)
		}
		var out TextArray
		if err := out.Scan(v); err != nil {
			t.Fatal(err)
		}
		if len(out) != len(in) {
			t.Fatalf("len %d, want %d (%v)", len(out), len(in), v)
		}
		for i := range in {
			if out[i] != in[i] {
				t.Fatalf("element %d = %q, want %q", i, out[i], in[i])
			}
		}
	}
}

func TestTextArrayNullAndUnquoted(t *testing.T) {
	empty := TextArray{}
	if v, err := empty.Value(); err != nil || v != "{}" {
		t.Fatalf("empty = %v %v", v, err)
	}
	var missing TextArray
	if v, err := missing.Value(); err != nil || v != nil {
		t.Fatalf("nil = %v %v", v, err)
	}
	var got TextArray
	if err := got.Scan(nil); err != nil || got != nil {
		t.Fatalf("scan nil = %#v %v", got, err)
	}
	if err := got.Scan("{a,b}"); err != nil || len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("unquoted = %#v %v", got, err)
	}
	if err := got.Scan("{}"); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty scan = %#v %v", got, err)
	}
}
