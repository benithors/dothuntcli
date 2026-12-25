package whois

import "testing"

func TestClassify_Available(t *testing.T) {
	t.Parallel()

	status, pattern := classify("example.com", `No match for "EXAMPLE.COM".`)
	if status != "available" {
		t.Fatalf("status=%q, want available", status)
	}
	if pattern == "" {
		t.Fatalf("pattern should not be empty")
	}
}

func TestClassify_Taken(t *testing.T) {
	t.Parallel()

	for _, remark := range []string{"contact not found", "related domain not found", "no data found", "old status: free"} {
		status, _ := classify("example.com", "Domain Name: example.com\nRegistrar: X\nRemarks: "+remark+"\n")
		if status != "taken" {
			t.Errorf("remark %q: status=%q, want taken", remark, status)
		}
	}
}

func TestReferralSkipsEmptyFields(t *testing.T) {
	if _, err := referralServer("whois:   ", "com"); err == nil {
		t.Fatal("empty referral accepted")
	}
	if got, err := referralServer("whois:\nWHOIS: registry.test\n", "com"); err != nil || got != "registry.test" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestClassifyExactDomainWithoutRegistrar(t *testing.T) {
	status, _ := classify("example.com", "Domain: example.com\r\n")
	if status != "taken" {
		t.Fatalf("status=%q, want taken", status)
	}
}

func TestClassifyFreeStatus(t *testing.T) {
	status, _ := classify("example.com", "Domain: example.com\nStatus: free\n")
	if status != "available" {
		t.Fatalf("status=%q, want available", status)
	}
}
