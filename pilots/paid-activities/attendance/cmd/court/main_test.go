package main

import "testing"

func TestPaymentURL(t *testing.T) {
	for input, want := range map[string]string{
		" @sample_demo ":                            "https://revolut.me/sample_demo",
		"sample_demo":                               "https://revolut.me/sample_demo",
		"https://revolut.me/sample_demo":            "https://revolut.me/sample_demo",
		"https://www.revolut.com/payment-link/demo": "https://www.revolut.com/payment-link/demo",
	} {
		if got, err := paymentURL(input); err != nil || got != want {
			t.Errorf("%q => %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "@@sample", "@", "http://revolut.me/demo", "https://user@revolut.me/demo", "https://revolut.me.example.org/demo", "https://revolut.me/a/b", "https://revolut.com/blog"} {
		if _, err := paymentURL(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}

func TestWalkInAndChange(t *testing.T) {
	actions := []action{{Kind: "pay", ID: "1"}, {Kind: "walkPaid", Name: "Demo"}, {Kind: "start"}}
	b, err := replay(actions)
	if err != nil || b.Price != 400 || b.Rows[0].Cash != 500 || b.Rows[0].Applied != 400 || b.Rows[7].Applied != 400 || b.Rows[1].Applied != 0 {
		t.Fatalf("incorrect split %+v %v", b, err)
	}
	b, err = replay(append(actions, action{Kind: "return", ID: "1"}, action{Kind: "pay", ID: "2"}))
	if err != nil || b.Rows[0].Cash != 400 || b.Rows[1].Applied != 400 {
		t.Fatalf("incorrect settlement %+v %v", b, err)
	}
}

func TestEarlyPaymentCannotBecomeFalseSettlement(t *testing.T) {
	_, err := replay([]action{{Kind: "guest", ID: "guest", Answer: "yes"}, {Kind: "pay", ID: "1"}, {Kind: "guest", ID: "guest", Answer: "no"}})
	if err == nil {
		t.Fatal("expected a warning before increasing an already paid share")
	}
}
