package domain

import "testing"

func TestVectorValueUsesPgvectorLiteral(t *testing.T) {
	value, err := Vector{0.1, 0.2, 0.3}.Value()
	if err != nil {
		t.Fatalf("vector value: %v", err)
	}

	if value != "[0.1,0.2,0.3]" {
		t.Fatalf("unexpected vector literal: %v", value)
	}
}

func TestVectorScanParsesPgvectorLiteral(t *testing.T) {
	var vector Vector
	if err := vector.Scan([]byte("[0.1,0.2,0.3]")); err != nil {
		t.Fatalf("scan vector: %v", err)
	}

	if len(vector) != 3 || vector[0] != 0.1 || vector[2] != 0.3 {
		t.Fatalf("unexpected vector: %#v", vector)
	}
}
