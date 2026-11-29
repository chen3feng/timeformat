package timeformat_test

import "testing"

func expectTrue(t *testing.T, value bool) {
	t.Helper()
	if !value {
		t.Errorf("expect true, got false")
	}
}

func expectEq[T comparable](t *testing.T, a, b T) {
	t.Helper()
	if a != b {
		t.Errorf("expect %v == %v", a, b)
	}
}

func expectNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("expect nil error, got %v", err)
	}
}
