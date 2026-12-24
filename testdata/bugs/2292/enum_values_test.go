// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package models

import (
	"reflect"
	"testing"
)

func TestEnumValues(t *testing.T) {
	if got := ListEnumValues(); !reflect.DeepEqual(got, []List{ListLISTONE, ListLISTTWO, ListLISTTHREE}) {
		t.Fatalf("ListEnumValues() = %v", got)
	}
	if got := CountEnumValues(); !reflect.DeepEqual(got, []Count{1, 2, 3}) {
		t.Fatalf("CountEnumValues() = %v", got)
	}
	if got := PetStatusEnumValues(); !reflect.DeepEqual(got, []string{"available", "pending", "sold"}) {
		t.Fatalf("PetStatusEnumValues() = %v", got)
	}

	values := ListEnumValues()
	values[0] = "changed"
	if ListEnumValues()[0] != ListLISTONE {
		t.Fatal("changing the returned slice changed the enum")
	}
}
