package check

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestCompareFindsWhatMatters(t *testing.T) {
	for name, c := range map[string]struct {
		was, is string
		how     How
		want    []string
	}{
		"the same":              {`{"a":[1,{"b":null}]}`, `{"a":[1,{"b":null}]}`, How{}, nil},
		"a value":               {`{"a":{"b":1}}`, `{"a":{"b":2}}`, How{}, []string{"a.b"}},
		"the last digit":        {`{"a":1234567890123456788}`, `{"a":1234567890123456789}`, How{}, []string{"a"}},
		"a type":                {`{"a":"1"}`, `{"a":1}`, How{Shape: true}, []string{"a"}},
		"a value, by its shape": {`{"a":"1"}`, `{"a":"2"}`, How{Shape: true}, nil},
		"a field that is gone":  {`{"a":1,"b":1}`, `{"a":1}`, How{Shape: true}, []string{"b"}},
		"a new field":           {`{"a":1}`, `{"a":1,"b":1}`, How{}, []string{"b"}},
		"a longer list":         {`[1]`, `[1,2]`, How{}, []string{"[1]"}},
		"a longer list, shape":  {`[1]`, `[1,2]`, How{Shape: true}, nil},
		"ignored in a list":     {`{"a":[{"id":1,"x":1}]}`, `{"a":[{"id":2,"x":2}]}`, How{Ignore: []string{"a[*].id"}}, []string{"a[0].x"}},
		"an object or a list":   {`{"a":{}}`, `{"a":[]}`, How{}, []string{"a"}},
	} {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, d := range Compare(answer(json.RawMessage(c.was), nil), answer(json.RawMessage(c.is), nil), c.how) {
				got = append(got, d.Path)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("it found %v, and not %v", got, c.want)
			}
		})
	}
}
