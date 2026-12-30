package internal

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestEventDecoding(t *testing.T) {
	for _, test := range []struct {
		input string
		want  Event
	}{
		{`{}`, Event{}},
		{`{"source":"aws.events","detail-type":"Scheduled Event","detail":{},"id":"x"}`, Event{}},
		{`{"force":true}`, Event{Force: true}},
		{`{"force":true,"locales":[]}`, Event{Force: true, Locales: []string{}}},
		{`{"force":true,"locales":["de_DE"]}`, Event{Force: true, Locales: []string{"de_DE"}}},
	} {
		var event Event
		if err := json.Unmarshal([]byte(test.input), &event); err != nil || !reflect.DeepEqual(event, test.want) {
			t.Errorf("%s: got %+v, %v; want %+v", test.input, event, err, test.want)
		}
	}

	for _, input := range []string{
		`null`,
		`{"source":"aws.events"}`,
		`{"detail-type":"Scheduled Event"}`,
		`{"source":"aws.events","detail-type":"Scheduled Event","force":true}`,
		`{"locale":["de-de"]}`,
		`{"force":true,"locale":["de-de"]}`,
		`{"force":true,"LOCALES":null}`,
		`{"force":true,"locales":null}`,
		`{"force":true,"locales":[null]}`,
		`{"force":null}`,
		`{"force":"true"}`,
	} {
		var event Event
		if err := json.Unmarshal([]byte(input), &event); err == nil {
			t.Errorf("accepted invalid event %s", input)
		}
	}
}

func TestLocaleSelection(t *testing.T) {
	params := [][]string{{"en_GB", "de_DE"}, {"ko_KR"}, {"de_DE", "fr_FR"}}

	for _, test := range []struct {
		event Event
		want  [][]string
	}{
		{Event{}, params},
		{Event{Force: true}, params},
		{Event{Force: true, Locales: []string{"DE-de", "de_DE"}}, [][]string{{"de_DE"}, nil, {"de_DE"}}},
		{Event{Force: true, Locales: []string{"en-gb", "unknown"}}, nil},
		{Event{Force: true, Locales: []string{}}, nil},
		{Event{Locales: []string{"de-de"}}, nil},
	} {
		got, err := selectLocales(test.event, params, func(p []string) []string { return p })
		if (err != nil) != (test.want == nil) || !reflect.DeepEqual(got, test.want) {
			t.Errorf("%+v: selected %v, error %v, want %v", test.event, got, err, test.want)
		}
	}
}
