// keys_test.go tests how key presses given as text become timed events.

package keys_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/Knatte18/lym-test/snake/player/keys"
)

func TestPressesBecomeEventsInTheOrderTheyAreDue(t *testing.T) {
	t.Parallel()
	var presses []keys.Press
	for _, text := range []string{"2s=Escape", "1s=Up", "1.02s=A"} {
		press, err := keys.ParsePress(text)
		if err != nil {
			t.Fatal(err)
		}
		presses = append(presses, press)
	}
	want := []keys.Event{
		{At: 1000 * time.Millisecond, Keysym: 0xff52, Down: true},
		{At: 1020 * time.Millisecond, Keysym: 'a', Down: true},
		{At: 1050 * time.Millisecond, Keysym: 0xff52},
		{At: 1070 * time.Millisecond, Keysym: 'a'},
		{At: 2000 * time.Millisecond, Keysym: 0xff1b, Down: true},
		{At: 2050 * time.Millisecond, Keysym: 0xff1b},
	}
	if got := keys.Schedule(presses); !reflect.DeepEqual(got, want) {
		t.Errorf("Schedule = %v; want %v", got, want)
	}
	for _, text := range []string{"Up", "soon=Up", "-1s=Up", "1s=Sideways"} {
		if _, err := keys.ParsePress(text); err == nil {
			t.Errorf("ParsePress(%q) gave no error", text)
		}
	}
}
