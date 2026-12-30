package yamltool

import (
	"fmt"
	"testing"
)

func TestUnmarshalYAML1(t *testing.T) {
	type ss struct {
		Name [2]string
	}
	data1 := []byte(`
name: ["123", "456"]
`)
	var s1 ss
	err := UnmarshalYAMLWithError(data1, &s1)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%+v\n", s1)
}

func TestUnmarshalYAML2(t *testing.T) {
	type ss struct {
		Name [2]string
	}
	data1 := []byte(`
"name"- ["123", "456"]
`)
	var s1 ss
	err := UnmarshalYAMLWithError(data1, &s1)
	if err == nil {
		fmt.Printf("%+v\n", s1)
		t.Fatal("syntax check failed")
	} else {
		fmt.Println(err)
	}
}

func TestUnmarshalYAML3(t *testing.T) {
	type ss struct {
		Name [2]string
	}
	data1 := []byte(`
name: ["123"]
`)
	var s1 ss
	err := UnmarshalYAMLWithError(data1, &s1)
	if err == nil {
		fmt.Printf("%+v\n", s1)
		t.Fatal("format check failed")
	} else {
		fmt.Println(err)
	}
}
