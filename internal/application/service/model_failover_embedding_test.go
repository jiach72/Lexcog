package service

import (
	"reflect"
	"testing"
)

func TestParseModelIDListAcceptsCommaSemicolonAndJSONArrayLikeValues(t *testing.T) {
	got := parseModelIDList(`["fallback-a", "fallback-b"; fallback-c
fallback-a]`)

	want := []string{"fallback-a", "fallback-b", "fallback-c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseModelIDList = %#v, want %#v", got, want)
	}
}

func TestParseModelIDListIgnoresEmptyValues(t *testing.T) {
	got := parseModelIDList(` , ; 
 "fallback" , `)

	want := []string{"fallback"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseModelIDList = %#v, want %#v", got, want)
	}
}
