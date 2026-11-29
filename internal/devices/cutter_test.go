package devices

import (
	"context"
	"strings"
	"testing"
)

type calls []string

func (c *calls) Run(_ context.Context, name string, args ...string) (string, error) {
	*c = append(*c, name+" "+strings.Join(args, " "))
	return "", nil
}

func TestTheOpenConnectionsOfANewlyBlockedDeviceAreEndedAFewTimesOnly(t *testing.T) {
	var blocked []string
	var ran calls
	c := &Cutter{Blocked: func() []string { return blocked }, Exec: &ran,
		Addresses: func(context.Context) map[string][]string {
			return map[string][]string{"a8:bb:cc:00:00:01": {"192.168.1.50", "fe80::1"}, "a8:bb:cc:00:00:02": {"192.168.1.60"}}
		}}
	c.Round(context.Background())
	if len(ran) != 0 {
		t.Fatalf("%q", ran)
	}
	blocked = []string{"A8:BB:CC:00:00:01"}
	c.Round(context.Background())
	want := "conntrack -D -s 192.168.1.50;conntrack -D --reply-src 192.168.1.50"
	if strings.Join(ran, ";") != want {
		t.Fatalf("%q", ran)
	}
	for i := 0; i < 5; i++ {
		c.Round(context.Background())
	}
	if len(ran) != 2*cutRounds {
		t.Errorf("%d commands", len(ran))
	}
	// unblocked and blocked again: again
	blocked, ran = nil, nil
	c.Round(context.Background())
	blocked = []string{"a8:bb:cc:00:00:01"}
	c.Round(context.Background())
	if len(ran) != 2 {
		t.Errorf("%q", ran)
	}
}
