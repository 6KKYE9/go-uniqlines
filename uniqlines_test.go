package main

import (
	"reflect"
	"testing"
)

func TestUnique(t *testing.T) {
	in := []string{"a", "b", "a", "c", "b"}
	got := Unique(in)
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestUniqueKeepEmpty(t *testing.T) {
	in := []string{"a", "", "a", "", "b"}
	got := UniqueKeepEmpty(in)
	want := []string{"a", "", "", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestCountDups(t *testing.T) {
	in := []string{"a", "a", "b"}
	got := CountDups(in)
	if got["a"] != 2 || got["b"] != 1 {
		t.Errorf("got %v", got)
	}
}

func TestSplitLines(t *testing.T) {
	got := SplitLines("a\r\nb\nc")
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}
