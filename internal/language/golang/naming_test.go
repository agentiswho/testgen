package golang

import "testing"

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Reject invalid password", "TestRejectInvalidPassword"}, {"HTTP request timeout", "TestHTTPRequestTimeout"}, {"reject-duplicate-email", "TestRejectDuplicateEmail"}, {"API returns 404", "TestAPIReturns404"}, {"TestAlreadyValid", "TestAlreadyValid"}, {"привет мир", "TestПриветМир"}, {"123", "Test123"},
	} {
		t.Run(tc.in, func(t *testing.T) {
			got, err := Normalize(tc.in)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}
	if _, err := Normalize("---"); err == nil {
		t.Fatal("expected error")
	}
}
