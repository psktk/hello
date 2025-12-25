package kata

import (
	"testing"

	"github.com/stretchr/testify/assert"
	// "github.com/zeebo/assert"
)

func TestAddString(t *testing.T) {
	given := ""
	expect := 0

	i := addString(given)

	if expect != i {
		t.Errorf("expect %q, actual %q\n", expect, i)
	}
}
func TestAddStringCase1(t *testing.T) {
	given := "1"
	expect := 1

	i := addString(given)

	if expect != i {
		t.Errorf("expect %q, actual %q\n", expect, i)
	}
}

func TestAddStringCase2(t *testing.T) {
	given := "1,2"
	expect := 3

	i := addString(given)

	if expect != i {
		t.Errorf("expect %q, actual %q\n", expect, i)
	}
}

func TestCouple(t *testing.T) {
	cases := []struct {
		s    string
		want []string
	}{
		{s: "", want: []string{}},
		{s: "golang", want: []string{"go", "la", "ng"}},
		{s: "arise", want: []string{"ar", "is", "e*"}},
	}

	for _, c := range cases {
		assert.Equal(t, c.want, Couple(c.s))
	}
}

func TestCoupleThai(t *testing.T) {
	cases := []struct {
		s    string
		want []string
	}{
		{s: "", want: []string{}},
		{s: "สกลนคร", want: []string{"สก", "ลน", "คร"}},
	}

	for _, c := range cases {
		assert.Equal(t, c.want, CoupleThai(c.s))
	}
}
